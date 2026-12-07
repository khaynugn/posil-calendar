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
	// 반복하던 건(1)은 상태 · 칩 · 체크리스트 · 메모를 지닌 채 첫 날짜의 예외 건이 되고, 같은 내용의 원본(3)이 새로 생긴다 (0004).
	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 3 {
		t.Fatalf("목록 = %+v, %v", tasks, err)
	}
	report, series := tasks[0], tasks[2]
	if report.ID != 1 || report.Title != "주간보고" || report.Status != "doing" || report.Repeat != "" || report.Start != "2026-12-04" || report.DueTime != "" ||
		report.SeriesID != series.ID || report.SeriesDate != "2026-12-04" ||
		len(report.ChipIDs) != 1 || report.ChipIDs[0] != 5 || len(report.Checks) != 2 || !report.Checks[0].Done || len(report.Logs) != 1 {
		t.Fatalf("옮긴 뒤 업무 = %+v", report)
	}
	if !series.IsSeries() || series.Repeat != "weekly" || series.Status != "todo" || series.SeriesDate != "" || series.Start != "2026-12-04" ||
		len(series.ChipIDs) != 1 || len(series.Checks) != 2 || series.Checks[0].Done || len(series.Logs) != 0 {
		t.Fatalf("새 원본 = %+v", series)
	}
	if plain := tasks[1]; plain.SeriesID != 0 || plain.Repeat != "" {
		t.Fatalf("반복 없던 건 = %+v", plain)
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
	if err := s.db.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM checks WHERE task_id = 1) + (SELECT count(*) FROM logs WHERE task_id = 1) + (SELECT count(*) FROM task_chips WHERE task_id = 1)").Scan(&left); err != nil || left != 0 {
		t.Fatalf("딸린 줄이 %d개 남았다 (%v)", left, err)
	}
}
