package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"work-planner/internal/domain"
)

// 실제 SQLite 파일에 대해 테스트한다 (임시 폴더).
func open(t *testing.T) (*Store, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "data", "work.db")
	s, err := Open(file)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, file
}

func TestOpenIsRepeatable(t *testing.T) {
	s, file := open(t)
	ctx := context.Background()
	if _, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "남는 업무", Priority: domain.PriorityNormal}, time.Now()); err != nil {
		t.Fatal(err)
	}
	s.Close()

	// 다시 열어도 스키마를 또 만들려다 실패하지 않고, 데이터가 그대로 있어야 한다.
	again, err := Open(file)
	if err != nil {
		t.Fatalf("다시 열기: %v", err)
	}
	defer again.Close()
	tasks, err := again.ListTasks(ctx)
	if err != nil || len(tasks) != 1 || tasks[0].Title != "남는 업무" {
		t.Fatalf("다시 연 뒤 목록 = %+v, %v", tasks, err)
	}
}

func TestCreateAndListTasks(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	buy, _, err := s.EnsureChip(ctx, "구매", 250)
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := s.EnsureChip(ctx, "문서", 150)
	if err != nil {
		t.Fatal(err)
	}

	created, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindTask, Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08",
		Priority: domain.PriorityHigh, ChipIDs: []int64{doc.ID, buy.ID},
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != domain.StatusTodo || created.DoneAt != "" || created.Start != "2026-12-03" {
		t.Fatalf("만든 업무 = %+v", created)
	}
	// 칩은 붙인 순서를 지킨다.
	if len(created.ChipIDs) != 2 || created.ChipIDs[0] != doc.ID || created.ChipIDs[1] != buy.ID {
		t.Fatalf("칩 순서 = %v", created.ChipIDs)
	}

	undated, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "날짜 미정", Priority: domain.PriorityNormal}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if undated.Start != "" || undated.Due != "" {
		t.Fatalf("날짜 미정은 빈 글자여야 한다: %+v", undated)
	}
	// 빈 목록도 null 이 아니라 빈 배열로 나가야 화면에서 바로 쓸 수 있다.
	if undated.ChipIDs == nil || undated.Checks == nil || undated.Logs == nil {
		t.Fatalf("딸린 목록이 nil 이다: %+v", undated)
	}

	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("목록 = %d건, %v", len(tasks), err)
	}
	if _, err := s.GetTask(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 업무 조회 = %v", err)
	}
}

func TestSchemaRejectsBadRows(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	bad := []domain.TaskInput{
		{Kind: domain.KindTask, Title: "거꾸로", Start: "2026-12-09", Due: "2026-12-08", Priority: 2},
		{Kind: domain.KindTask, Title: "한쪽만", Start: "2026-12-09", Priority: 2},
		{Kind: domain.KindTask, Title: "우선순위", Priority: 9},
		{Kind: "memo", Title: "종류", Priority: 2},
		{Kind: domain.KindTask, Title: "없는 칩", Priority: 2, ChipIDs: []int64{12345}},
	}
	for _, in := range bad {
		if _, err := s.CreateTask(ctx, in, time.Now()); err == nil {
			t.Errorf("DB 가 %q 를 받아들였다", in.Title)
		}
	}
	// 실패한 저장은 흔적을 남기지 않는다 (업무만 들어가고 칩 연결이 빠지는 일이 없어야 한다).
	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 0 {
		t.Fatalf("실패한 저장이 남았다: %+v, %v", tasks, err)
	}
}

func TestEnsureChipIgnoresSpacingAndCase(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	first, created, err := s.EnsureChip(ctx, "기획 회의", 295)
	if err != nil || !created {
		t.Fatalf("첫 칩 = %+v, %v, %v", first, created, err)
	}
	same, created, err := s.EnsureChip(ctx, "기획회의", 10)
	if err != nil || created || same.ID != first.ID || same.Hue != 295 {
		t.Fatalf("같은 이름은 기존 칩을 돌려줘야 한다: %+v, %v, %v", same, created, err)
	}
	chips, err := s.ListChips(ctx)
	if err != nil || len(chips) != 1 {
		t.Fatalf("칩 목록 = %+v, %v", chips, err)
	}
}

func TestSettings(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	if v, err := s.GetSetting(ctx, "hotkey", "Ctrl+Alt+Space"); err != nil || v != "Ctrl+Alt+Space" {
		t.Fatalf("기본값 = %q, %v", v, err)
	}
	if err := s.SetSetting(ctx, "hotkey", "Ctrl+Shift+K"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, "hotkey", "Ctrl+Alt+N"); err != nil {
		t.Fatal(err)
	}
	if v, err := s.GetSetting(ctx, "hotkey", ""); err != nil || v != "Ctrl+Alt+N" {
		t.Fatalf("덮어쓴 값 = %q, %v", v, err)
	}
}

func TestUpdateAndDeleteTask(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	buy, _, _ := s.EnsureChip(ctx, "구매", 250)
	doc, _, _ := s.EnsureChip(ctx, "문서", 150)
	task, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindTask, Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08",
		Priority: domain.PriorityNormal, ChipIDs: []int64{buy.ID},
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	task.Title, task.Start, task.Due = "금액표 갱신", "", ""
	task.Status, task.DoneAt, task.HoldReason = domain.StatusDone, "2026-12-04", "회신 대기"
	task.ChipIDs = []int64{doc.ID, buy.ID}
	if err := s.UpdateTask(ctx, task, "상태 대기 → 완료", now); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "금액표 갱신" || got.Start != "" || got.Status != domain.StatusDone || got.DoneAt != "2026-12-04" || got.HoldReason != "회신 대기" {
		t.Fatalf("고친 업무 = %+v", got)
	}
	if len(got.ChipIDs) != 2 || got.ChipIDs[0] != doc.ID {
		t.Fatalf("칩 = %v", got.ChipIDs)
	}
	if len(got.Logs) != 1 || !got.Logs[0].Auto || got.Logs[0].Date != "2026-12-04" {
		t.Fatalf("자동 기록 = %+v", got.Logs)
	}

	// 없는 칩을 붙이려는 수정은 통째로 되돌려진다.
	broken := got
	broken.Title, broken.ChipIDs = "깨진 수정", []int64{999}
	if err := s.UpdateTask(ctx, broken, "", now); err == nil {
		t.Fatal("없는 칩을 받아들였다")
	}
	if after, _ := s.GetTask(ctx, task.ID); after.Title != "금액표 갱신" || len(after.ChipIDs) != 2 {
		t.Fatalf("실패한 수정이 남았다: %+v", after)
	}
	if err := s.UpdateTask(ctx, domain.Task{ID: 999, Title: "x", Status: domain.StatusTodo, Priority: 2}, "", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 업무 수정 = %v", err)
	}

	// 칩을 지우면 업무에서 칩만 떨어진다.
	if err := s.DeleteChip(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	if after, _ := s.GetTask(ctx, task.ID); len(after.ChipIDs) != 1 || after.ChipIDs[0] != buy.ID {
		t.Fatalf("칩 삭제 뒤 = %v", after.ChipIDs)
	}

	if err := s.DeleteTask(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTask(ctx, task.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("두 번 지우기 = %v", err)
	}
	// 딸린 줄도 함께 지워져야 한다.
	var left int
	if err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM logs) + (SELECT COUNT(*) FROM task_chips)`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("딸린 줄이 남았다: %d, %v", left, err)
	}
}

func TestChecksAndLogs(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	task, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "설계서 갱신", Priority: 2}, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"초안", "검토"} {
		if err := s.AddCheck(ctx, task.ID, text); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddLog(ctx, task.ID, "초안 작성", now); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetTask(ctx, task.ID)
	if len(got.Checks) != 2 || got.Checks[0].Text != "초안" || got.Checks[1].Done {
		t.Fatalf("체크리스트 = %+v", got.Checks)
	}
	if len(got.Logs) != 1 || got.Logs[0].Auto || got.Logs[0].Date != "2026-12-04" {
		t.Fatalf("메모 = %+v", got.Logs)
	}

	if err := s.SetCheckDone(ctx, got.Checks[1].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCheck(ctx, got.Checks[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteLog(ctx, got.Logs[0].ID); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetTask(ctx, task.ID)
	if len(got.Checks) != 1 || !got.Checks[0].Done || len(got.Logs) != 0 {
		t.Fatalf("고친 뒤 = %+v / %+v", got.Checks, got.Logs)
	}

	// 없는 대상은 조용히 넘어가지 않는다.
	if err := s.AddCheck(ctx, 999, "x"); err == nil {
		t.Fatal("없는 업무에 단계를 달았다")
	}
	if err := s.SetCheckDone(ctx, 999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 단계 = %v", err)
	}
	if err := s.DeleteLog(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 메모 = %v", err)
	}
}
