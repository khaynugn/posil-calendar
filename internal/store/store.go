// Package store 는 SQLite 파일 하나에 데이터를 읽고 쓴다. SQL 은 이 패키지 안에만 둔다.
package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 순수 Go SQLite 드라이버 (C 컴파일러 불필요)
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Store 는 열려 있는 데이터 파일이다.
type Store struct {
	db   *sql.DB
	file string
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

	s := &Store{db: db, file: file}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 는 데이터 파일을 닫는다.
func (s *Store) Close() error { return s.db.Close() }

// File 은 데이터 파일의 경로다.
func (s *Store) File() string { return s.file }

// migrate 는 migrations 폴더의 SQL 을 번호순으로, 아직 적용하지 않은 것만 실행한다.
// 적용한 번호는 PRAGMA user_version 에 남긴다.
func (s *Store) migrate(ctx context.Context) error {
	var current int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("스키마 판 읽기: %w", err)
	}
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("스키마 파일 찾기: %w", err)
	}
	sort.Strings(names)
	for _, name := range names {
		version, err := strconv.Atoi(strings.SplitN(path.Base(name), "_", 2)[0])
		if err != nil {
			return fmt.Errorf("스키마 파일 이름은 번호로 시작해야 합니다: %s", name)
		}
		if version <= current {
			continue
		}
		body, err := migrationFiles.ReadFile(name)
		if err != nil {
			return fmt.Errorf("스키마 파일 읽기 %s: %w", name, err)
		}
		err = s.withTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(body)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version))
			return err
		})
		if err != nil {
			return fmt.Errorf("스키마 올리기 %s: %w", name, err)
		}
	}
	return nil
}

// withTx 는 fn 을 트랜잭션 하나로 실행한다. fn 이 오류를 내면 모두 되돌린다.
func (s *Store) withTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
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
	res, err := s.db.ExecContext(ctx, query, args...)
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
