package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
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

	// 우선순위를 비워 보내도 기본값으로 저장된다.
	task, err := tasks.Create(ctx, domain.TaskInput{Title: " 견적 비교 ", Due: "2026-12-04"})
	if err != nil {
		t.Fatal(err)
	}
	if task.Title != "견적 비교" || task.Start != "2026-12-04" || task.Important {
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
	if err := tasks.Update(ctx, task.ID, domain.TaskPatch{Status: &done, ChipIDs: []int64{chip.ID}}); err != nil {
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
	if err := tasks.Update(ctx, task.ID, domain.TaskPatch{Title: &empty}); err == nil {
		t.Fatal("빈 제목은 거절해야 한다")
	}
	if err := tasks.Update(ctx, 999, domain.TaskPatch{}); !errors.Is(err, store.ErrNotFound) {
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

func TestDuplicateTo(t *testing.T) {
	tasks, _, rec := setup(t)
	ctx := context.Background()
	tasks.now = func() time.Time { return time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local) }

	task, err := tasks.Create(ctx, domain.TaskInput{Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-05", Time: "10:00"})
	if err != nil {
		t.Fatal(err)
	}
	if err := tasks.AddCheck(ctx, task.ID, "금액표"); err != nil {
		t.Fatal(err)
	}
	rec.events = nil

	// 사본은 놓은 기간에 생기고, 원본은 그대로다. 알림은 한 번이다 (사본이 원래 날짜에 잠깐 보이지 않는다).
	if err := tasks.DuplicateTo(ctx, task.ID, "2026-12-10", "2026-12-12"); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) != 1 {
		t.Fatalf("알림 = %v", rec.events)
	}
	list, _ := tasks.List(ctx)
	if len(list) != 2 {
		t.Fatalf("목록 = %+v", list)
	}
	original, copied := list[0], list[1]
	if original.ID != task.ID {
		original, copied = copied, original
	}
	if original.Start != "2026-12-03" || original.Due != "2026-12-05" {
		t.Fatalf("원본 = %+v", original)
	}
	if copied.Title != "견적 비교" || copied.Start != "2026-12-10" || copied.Due != "2026-12-12" || copied.Time != "10:00" || len(copied.Checks) != 1 {
		t.Fatalf("사본 = %+v", copied)
	}

	// 잘못된 기간은 거절하고 사본도 남기지 않는다.
	rec.events = nil
	if err := tasks.DuplicateTo(ctx, task.ID, "2026-12-12", "2026-12-10"); err == nil {
		t.Fatal("시작이 마감보다 늦은 기간은 거절해야 한다")
	}
	if err := tasks.DuplicateTo(ctx, 999, "2026-12-10", "2026-12-10"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("없는 업무 = %v", err)
	}
	if list, _ := tasks.List(ctx); len(list) != 2 || len(rec.events) != 0 {
		t.Fatalf("실패한 뒤 목록 = %d건, 알림 = %v", len(list), rec.events)
	}

	// 반복 원본을 복사하면 반복 없는 평범한 업무가 생기고, 반복은 그대로다.
	weekly := domain.RepeatWeekly
	if err := tasks.Update(ctx, task.ID, domain.TaskPatch{Repeat: &weekly}); err != nil {
		t.Fatal(err)
	}
	var series domain.Task
	list, _ = tasks.List(ctx)
	for _, x := range list {
		if x.Repeat != domain.RepeatNone {
			series = x
		}
	}
	if series.ID == 0 {
		t.Fatalf("반복 원본이 없다: %+v", list)
	}
	if err := tasks.DuplicateTo(ctx, series.ID, "2026-12-20", "2026-12-22"); err != nil {
		t.Fatal(err)
	}
	after, _ := tasks.List(ctx)
	if len(after) != len(list)+1 {
		t.Fatalf("반복 복사 뒤 %d건 (전 %d건)", len(after), len(list))
	}
	for _, x := range after {
		if x.Start == "2026-12-20" && (x.Repeat != domain.RepeatNone || x.SeriesID != 0 || x.Due != "2026-12-22") {
			t.Fatalf("반복 사본 = %+v", x)
		}
		if x.ID == series.ID && (x.Repeat != domain.RepeatWeekly || x.Start != series.Start) {
			t.Fatalf("반복 원본이 바뀌었다 = %+v", x)
		}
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
