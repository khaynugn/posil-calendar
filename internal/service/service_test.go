package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"work-planner/internal/domain"
	"work-planner/internal/store"
)

type recorder struct{ events []string }

func (r *recorder) Emit(event string) { r.events = append(r.events, event) }

func setup(t *testing.T) (*TaskService, *ChipService, *recorder) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "work.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	rec := &recorder{}
	return NewTaskService(st, rec), NewChipService(st, rec), rec
}

func TestCreateValidatesThenNotifies(t *testing.T) {
	tasks, _, rec := setup(t)
	ctx := context.Background()

	if _, err := tasks.Create(ctx, domain.TaskInput{Title: "  "}); err == nil {
		t.Fatal("빈 제목은 거절해야 한다")
	}
	if len(rec.events) != 0 {
		t.Fatalf("실패한 요청은 알리지 않는다: %v", rec.events)
	}

	// 종류 · 우선순위를 비워 보내도 기본값으로 저장된다.
	task, err := tasks.Create(ctx, domain.TaskInput{Title: " 견적 비교 ", Due: "2026-12-04"})
	if err != nil {
		t.Fatal(err)
	}
	if task.Title != "견적 비교" || task.Start != "2026-12-04" || task.Kind != domain.KindTask || task.Priority != domain.PriorityNormal {
		t.Fatalf("저장된 업무 = %+v", task)
	}
	if len(rec.events) != 1 || rec.events[0] != EventTasksChanged {
		t.Fatalf("알림 = %v", rec.events)
	}
}

func TestUpdateFlow(t *testing.T) {
	tasks, chips, rec := setup(t)
	ctx := context.Background()
	tasks.now = func() time.Time { return time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local) }

	chip, err := chips.Ensure(ctx, "구매", 250)
	if err != nil {
		t.Fatal(err)
	}
	task, err := tasks.Create(ctx, domain.TaskInput{Title: "견적 비교", Due: "2026-12-08"})
	if err != nil {
		t.Fatal(err)
	}
	rec.events = nil

	done := domain.StatusDone
	if _, err := tasks.Update(ctx, task.ID, domain.TaskPatch{Status: &done, ChipIDs: []int64{chip.ID}}); err != nil {
		t.Fatal(err)
	}
	if err := tasks.AddCheck(ctx, task.ID, " 금액표 "); err != nil {
		t.Fatal(err)
	}
	if err := tasks.AddLog(ctx, task.ID, "두 곳 견적 받음"); err != nil {
		t.Fatal(err)
	}
	list, err := tasks.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("목록 = %+v, %v", list, err)
	}
	got := list[0]
	if got.Status != domain.StatusDone || got.DoneAt != "2026-12-04" || len(got.ChipIDs) != 1 || got.Due != "2026-12-08" {
		t.Fatalf("고친 업무 = %+v", got)
	}
	if len(got.Checks) != 1 || got.Checks[0].Text != "금액표" || len(got.Logs) != 2 {
		t.Fatalf("딸린 것 = %+v / %+v", got.Checks, got.Logs)
	}
	if len(rec.events) != 3 {
		t.Fatalf("바꿀 때마다 한 번씩 알려야 한다: %v", rec.events)
	}

	// 거절된 요청은 저장도 알림도 없다.
	rec.events = nil
	empty := " "
	if _, err := tasks.Update(ctx, task.ID, domain.TaskPatch{Title: &empty}); err == nil {
		t.Fatal("빈 제목은 거절해야 한다")
	}
	if _, err := tasks.Update(ctx, 999, domain.TaskPatch{}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("없는 업무 = %v", err)
	}
	if err := tasks.AddCheck(ctx, task.ID, "  "); err == nil {
		t.Fatal("빈 단계는 거절해야 한다")
	}
	if len(rec.events) != 0 {
		t.Fatalf("실패한 요청은 알리지 않는다: %v", rec.events)
	}

	// 칩을 지우면 칩 목록과 업무 목록이 모두 바뀐다.
	if err := chips.Delete(ctx, chip.ID); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 2 {
		t.Fatalf("칩 삭제 알림 = %v", rec.events)
	}
	if err := tasks.Delete(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := tasks.List(ctx); len(list) != 0 {
		t.Fatalf("지운 뒤 목록 = %+v", list)
	}
}

func TestEnsureChipNotifiesOnlyWhenCreated(t *testing.T) {
	_, chips, rec := setup(t)
	ctx := context.Background()

	first, err := chips.Ensure(ctx, " 기획 회의 ", 295)
	if err != nil || first.Name != "기획 회의" {
		t.Fatalf("첫 칩 = %+v, %v", first, err)
	}
	again, err := chips.Ensure(ctx, "기획회의", 10)
	if err != nil || again.ID != first.ID {
		t.Fatalf("같은 칩 = %+v, %v", again, err)
	}
	if len(rec.events) != 1 || rec.events[0] != EventChipsChanged {
		t.Fatalf("새로 만들 때만 알려야 한다: %v", rec.events)
	}
	if _, err := chips.Ensure(ctx, "", 10); err == nil {
		t.Fatal("빈 이름은 거절해야 한다")
	}
}
