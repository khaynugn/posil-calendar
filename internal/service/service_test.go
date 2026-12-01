package service

import (
	"context"
	"path/filepath"
	"testing"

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
