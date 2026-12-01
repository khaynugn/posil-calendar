package service

import (
	"context"
	"time"

	"work-planner/internal/domain"
	"work-planner/internal/store"
)

// TaskService 는 업무 · 일정을 다루는 API 다.
type TaskService struct {
	store  *store.Store
	notify Notifier
	now    func() time.Time
}

func NewTaskService(st *store.Store, notify Notifier) *TaskService {
	return &TaskService{store: st, notify: notify, now: time.Now}
}

// List 는 모든 업무 · 일정을 돌려준다.
func (s *TaskService) List(ctx context.Context) ([]domain.Task, error) {
	return s.store.ListTasks(ctx)
}

// Create 는 새 업무 · 일정을 저장하고 모든 창에 알린다.
func (s *TaskService) Create(ctx context.Context, in domain.TaskInput) (domain.Task, error) {
	in = in.Normalized()
	if err := in.Validate(); err != nil {
		return domain.Task{}, err
	}
	task, err := s.store.CreateTask(ctx, in, s.now())
	if err != nil {
		return domain.Task{}, err
	}
	s.notify.Emit(EventTasksChanged)
	return task, nil
}
