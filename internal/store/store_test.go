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
