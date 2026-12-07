package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// dataTables 는 업무 데이터가 들어 있는 표다 (부모 → 자식 순서).
// 복원은 이 표들만 바꾼다. 설정은 PC 마다 다를 수 있어서(백업 폴더, 단축키) 그대로 둔다.
var dataTables = []string{"tasks", "chips", "task_chips", "checks", "logs", "repeat_skips"}

// BackupTo 는 지금 데이터의 온전한 사본을 file 로 만든다.
// SQLite 의 VACUUM INTO 를 쓰므로 프로그램을 쓰는 중에 만들어도 깨진 파일이 나오지 않는다.
// 같은 이름의 파일이 있으면 덮어쓰지 않고 오류를 돌려준다.
//
// 만드는 동안에는 임시 이름(file + ".tmp")을 쓰고 다 만든 뒤에 이름을 바꾼다.
// 중간에 실패하거나 프로그램이 꺼져도 반쯤 쓰인 파일이 백업처럼 남지 않게 하려는 것이다.
func (s *Store) BackupTo(ctx context.Context, file string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("백업 폴더 만들기: %w", err)
	}
	if _, err := os.Stat(file); err == nil {
		return fmt.Errorf("같은 이름의 백업이 이미 있습니다: %s", filepath.Base(file))
	}
	partial := file + ".tmp"
	if err := os.Remove(partial); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("지난번에 만들다 만 백업 지우기: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", partial); err != nil {
		os.Remove(partial) // VACUUM INTO 는 실패해도 만들던 파일을 남긴다
		return fmt.Errorf("백업 만들기: %w", err)
	}
	if err := os.Rename(partial, file); err != nil {
		os.Remove(partial)
		return fmt.Errorf("백업 마무리: %w", err)
	}
	return nil
}

// RestoreFrom 은 백업 파일의 업무 데이터로 지금 데이터를 통째로 바꾼다. 설정은 바꾸지 않는다.
// 백업 파일 자체는 건드리지 않는다: 사본을 만들어 지금 스키마로 올린 뒤 그 사본에서 옮긴다.
// 중간에 실패하면 지금 데이터는 그대로 남는다 (한 트랜잭션).
func (s *Store) RestoreFrom(ctx context.Context, file string) error {
	version, err := schemaVersionOf(ctx, file)
	if err != nil {
		return fmt.Errorf("백업 파일을 읽을 수 없습니다: %w", err)
	}
	if version < 1 {
		return errors.New("이 프로그램의 백업 파일이 아닙니다")
	}
	if latest, err := latestSchemaVersion(); err != nil {
		return err
	} else if version > latest {
		return errors.New("더 새로운 판의 프로그램에서 만든 백업이라 불러올 수 없습니다")
	}

	source, err := copyToTemp(file, filepath.Dir(s.file))
	if err != nil {
		return fmt.Errorf("백업 파일 복사: %w", err)
	}
	defer os.Remove(source)
	upgraded, err := Open(source) // 옛 스키마의 백업이면 여기서 지금 스키마로 올라간다
	if err != nil {
		return fmt.Errorf("백업 파일 준비: %w", err)
	}
	if err := upgraded.Close(); err != nil {
		return fmt.Errorf("백업 파일 준비: %w", err)
	}

	// ATTACH 는 연결 하나에만 걸리므로 그 연결을 붙잡고 끝까지 쓴다.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("복원 준비: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS backup", source); err != nil {
		return fmt.Errorf("백업 파일 열기: %w", err)
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), "DETACH DATABASE backup")

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("복원 시작: %w", err)
	}
	if err := copyDataTables(ctx, tx); err != nil {
		tx.Rollback()
		return fmt.Errorf("복원: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("복원 마무리: %w", err)
	}
	return nil
}

func copyDataTables(ctx context.Context, tx *sql.Tx) error {
	// 표 사이의 참조는 다 옮긴 뒤(커밋할 때) 한꺼번에 확인한다.
	if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
		return err
	}
	for i := len(dataTables) - 1; i >= 0; i-- {
		if _, err := tx.ExecContext(ctx, "DELETE FROM main."+dataTables[i]); err != nil {
			return err
		}
	}
	// 두 파일이 같은 스키마 판이라 열 순서가 같다 (스키마는 migrations 로만 바뀐다).
	for _, table := range dataTables {
		if _, err := tx.ExecContext(ctx, "INSERT INTO main."+table+" SELECT * FROM backup."+table); err != nil {
			return fmt.Errorf("%s 옮기기: %w", table, err)
		}
	}
	return nil
}

// schemaVersionOf 는 SQLite 파일의 스키마 판 번호를 읽는다. 이 프로그램이 만든 파일이 아니면 0 이다.
func schemaVersionOf(ctx context.Context, file string) (int, error) {
	if _, err := os.Stat(file); err != nil {
		return 0, err
	}
	db, err := sql.Open("sqlite", file)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return 0, err
	}
	return version, nil
}

// latestSchemaVersion 은 이 프로그램이 아는 가장 높은 스키마 판 번호다.
func latestSchemaVersion() (int, error) {
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return 0, fmt.Errorf("스키마 파일 찾기: %w", err)
	}
	latest := 0
	for _, name := range names {
		version, err := strconv.Atoi(strings.SplitN(path.Base(name), "_", 2)[0])
		if err != nil {
			return 0, fmt.Errorf("스키마 파일 이름은 번호로 시작해야 합니다: %s", name)
		}
		latest = max(latest, version)
	}
	return latest, nil
}

// copyToTemp 는 file 을 dir 안의 임시 파일로 복사하고 그 경로를 돌려준다.
func copyToTemp(file, dir string) (string, error) {
	in, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(dir, "restore-*.db")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(out.Name())
		return "", err
	}
	if err := out.Close(); err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}
