package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// 0001 판 데이터 파일을 지금 판으로 올려도 업무 · 칩 · 체크리스트 · 메모가 그대로 남고,
// 외래 키(업무를 지우면 딸린 것도 지워짐)가 계속 걸려 있는지 본다.
func TestMigrateFromV1KeepsData(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", file+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	schema, err := migrationFiles.ReadFile("migrations/0001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	stmts := []string{
		string(schema),
		"PRAGMA user_version = 1",
		`INSERT INTO tasks (id, kind, title, start_date, due_date, status, priority, repeat, created_at, updated_at)
		 VALUES (1, 'task', '주간보고', '2026-12-04', '2026-12-04', 'doing', 1, 'weekly', 'c', 'u'),
		        (2, 'event', '정기 점검', '2026-12-10', '2026-12-11', 'todo', 2, '', 'c', 'u')`,
		"INSERT INTO chips (id, name, key, hue, sort) VALUES (5, '문서', '문서', 150, 0)",
		"INSERT INTO task_chips (task_id, chip_id, pos) VALUES (1, 5, 0)",
		"INSERT INTO checks (task_id, text, done, pos) VALUES (1, '초안', 1, 0), (1, '검토', 0, 1)",
		"INSERT INTO logs (task_id, date, text, auto, created_at) VALUES (1, '2026-12-03', '메모', 0, 'c')",
	}
	for _, q := range stmts {
		if _, err := old.ExecContext(ctx, q); err != nil {
			old.Close()
			t.Fatalf("옛 판 만들기: %v", err)
		}
	}
	old.Close()

	s, err := Open(file)
	if err != nil {
		t.Fatalf("올리기: %v", err)
	}
	defer s.Close()

	latest, err := latestSchemaVersion()
	if err != nil {
		t.Fatal(err)
	}
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != latest {
		t.Fatalf("스키마 판 = %d (최신 %d), %v", version, latest, err)
	}
	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("목록 = %+v, %v", tasks, err)
	}
	report := tasks[0]
	if report.ID != 1 {
		report = tasks[1]
	}
	if report.ID != 1 {
		t.Fatalf("업무 번호가 바뀌었다: %+v", tasks)
	}
	if report.Title != "주간보고" || report.Status != "doing" || report.Repeat != "weekly" || report.Start != "2026-12-04" || report.DueTime != "" ||
		len(report.ChipIDs) != 1 || report.ChipIDs[0] != 5 || len(report.Checks) != 2 || !report.Checks[0].Done || len(report.Logs) != 1 {
		t.Fatalf("옮긴 뒤 업무 = %+v", report)
	}

	// 새 값은 받고, 모르는 값은 여전히 거절한다.
	if _, err := s.db.ExecContext(ctx, "UPDATE tasks SET repeat = 'yearly' WHERE id = 1"); err != nil {
		t.Fatalf("매년 저장: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE tasks SET repeat = 'hourly' WHERE id = 1"); err == nil {
		t.Fatal("모르는 반복 값은 거절해야 한다")
	}
	// 외래 키가 다시 켜져 있어 업무를 지우면 체크리스트 · 메모 · 칩 연결도 지워진다.
	if _, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := s.db.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM checks) + (SELECT count(*) FROM logs) + (SELECT count(*) FROM task_chips)").Scan(&left); err != nil || left != 0 {
		t.Fatalf("딸린 줄이 %d개 남았다 (%v)", left, err)
	}
}
