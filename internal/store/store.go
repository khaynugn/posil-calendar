// Package store 는 SQLite 파일 하나에 데이터를 읽고 쓴다. SQL 은 이 패키지 안에만 둔다.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 순수 Go SQLite 드라이버 (C 컴파일러 불필요)
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Store 는 열려 있는 데이터 파일이다.
// InTx 안에서 받은 Store 는 q 가 그 트랜잭션이라, 같은 메서드들이 모두 그 트랜잭션 안에서 돈다.
type Store struct {
	db   *sql.DB
	q    querier
	tx   *sql.Tx // InTx 안이면 그 트랜잭션, 아니면 nil
	file string
}

// querier 는 *sql.DB 와 *sql.Tx 가 함께 가진 문장 실행 메서드다.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Open 은 데이터 파일을 열고(없으면 만들고) 스키마를 최신 판으로 올린다.
func Open(file string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, fmt.Errorf("데이터 폴더 만들기: %w", err)
	}
	db, err := sql.Open("sqlite", file+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("데이터 파일 열기: %w", err)
	}
	// 혼자 쓰는 프로그램이라 연결 하나면 충분하다. 연결이 하나면 쓰기끼리 잠금으로 부딪칠 일도 없다.
	db.SetMaxOpenConns(1)

	s := &Store{db: db, q: db, file: file}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 는 데이터 파일을 닫는다.
func (s *Store) Close() error { return s.db.Close() }

// migrate 는 migrations 폴더의 SQL 을 번호순으로, 아직 적용하지 않은 것만 실행한다.
// 적용한 번호는 PRAGMA user_version 에 남긴다.
func (s *Store) migrate(ctx context.Context) error {
	var current int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("스키마 판 읽기: %w", err)
	}
	list, err := migrations()
	if err != nil {
		return err
	}
	for _, m := range list {
		if m.version <= current {
			continue
		}
		body, err := migrationFiles.ReadFile(m.name)
		if err != nil {
			return fmt.Errorf("스키마 파일 읽기 %s: %w", m.name, err)
		}
		if err := s.applyMigration(ctx, string(body), m.version); err != nil {
			return fmt.Errorf("스키마 올리기 %s: %w", m.name, err)
		}
	}
	return nil
}

type migration struct {
	version int
	name    string
}

// migrations 는 스키마 파일들을 번호순으로 돌려준다. 파일 이름은 번호로 시작한다 (0001_init.sql).
func migrations() ([]migration, error) {
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return nil, fmt.Errorf("스키마 파일 찾기: %w", err)
	}
	list := make([]migration, 0, len(names))
	for _, name := range names {
		version, err := strconv.Atoi(strings.SplitN(path.Base(name), "_", 2)[0])
		if err != nil {
			return nil, fmt.Errorf("스키마 파일 이름은 번호로 시작해야 합니다: %s", name)
		}
		list = append(list, migration{version, name})
	}
	slices.SortFunc(list, func(a, b migration) int { return a.version - b.version })
	return list, nil
}

// applyMigration 은 스키마 파일 하나를 트랜잭션 하나로 실행한다.
// 표를 새로 만들어 옮기는 파일(0002 등)이 있어서 SQLite 의 절차대로 외래 키를 끄고 돌린다.
// 켜 둔 채로 표를 지우면 그 표를 가리키는 체크리스트 · 메모가 함께 지워진다.
// 외래 키 설정은 트랜잭션 안에서 바꿀 수 없고 연결마다 따로라, 연결 하나를 붙잡고 끄기 · 실행 · 켜기를 한다.
func (s *Store) applyMigration(ctx context.Context, body string, version int) (err error) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return err
	}
	// 다시 켜지 못하면 이 연결로 업무를 지울 때 딸린 줄이 남으므로, 열기를 실패로 돌린다.
	defer func() {
		if _, onErr := conn.ExecContext(context.WithoutCancel(ctx), "PRAGMA foreign_keys = ON"); onErr != nil && err == nil {
			err = fmt.Errorf("외래 키 다시 켜기: %w", onErr)
		}
	}()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // 커밋한 뒤에는 아무 일도 하지 않는다
	if _, err := tx.ExecContext(ctx, body); err != nil {
		return err
	}
	// 꺼 둔 동안 어긋난 참조가 생겼으면 되돌린다.
	broken, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	hasBroken := broken.Next()
	broken.Close()
	if hasBroken {
		return errors.New("옮긴 뒤 표 사이의 참조가 어긋났습니다")
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}

// InTx 는 fn 을 트랜잭션 하나로 실행한다. fn 이 받은 Store 의 메서드는 모두 이 트랜잭션 안에서 돌고,
// fn 이 오류를 내면 그동안 쓴 것을 모두 되돌린다. 여러 번 나눠 쓰는 서비스 동작(반복 수정 등)을 하나로 묶을 때 쓴다.
// 연결이 하나뿐이라(Open) fn 안에서는 받은 Store 만 써야 한다. 바깥 Store 를 쓰면 연결을 기다리며 멈춘다.
func (s *Store) InTx(ctx context.Context, fn func(st *Store) error) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		return fn(&Store{db: s.db, q: tx, tx: tx, file: s.file})
	})
}

// withTx 는 fn 을 트랜잭션 하나로 실행한다. fn 이 오류를 내면 모두 되돌린다.
// 이미 InTx 안이면 새로 열지 않고 그 트랜잭션에 이어 쓴다 (되돌리기 · 커밋은 InTx 가 한다).
func (s *Store) withTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	if s.tx != nil {
		return fn(s.tx)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// execOne 은 줄 하나를 바꾸는 문장을 실행한다. 바뀐 줄이 없으면 ErrNotFound 를 돌려준다.
// what 은 오류 글 앞에 붙는 설명이다 (예: "업무 지우기").
func (s *Store) execOne(ctx context.Context, what, query string, args ...any) error {
	res, err := s.q.ExecContext(ctx, query, args...)
	if err == nil {
		err = mustAffect(res)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

func mustAffect(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// stamp 는 만든 · 고친 시각을 DB 에 적는 글자다 (UTC).
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// nullable 은 빈 글자를 NULL 로 바꾼다 (날짜 미정 저장용).
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullableID 는 0 을 NULL 로 바꾼다 (원본 연결이 없는 줄).
func nullableID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}
