package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"work-planner/internal/domain"
	"work-planner/internal/store"
)

// TaskService 는 업무 · 일정을 다루는 API 다.
// 바꾸는 메서드는 오류만 돌려준다. 화면은 변경 알림을 받고 목록을 다시 읽는다.
type TaskService struct {
	store  *store.Store
	notify Notifier
	now    func() time.Time

	// Update 는 "읽고 → 고치고 → 쓰기"라서, 두 요청이 겹치면 먼저 쓴 값이 덮일 수 있다. 한 번에 하나만 들여보낸다.
	updating sync.Mutex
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

// Update 는 업무의 일부(제목 · 기간 · 상태 · 우선순위 · 칩 등)를 고친다. patch 에서 비운 항목은 그대로 둔다.
func (s *TaskService) Update(ctx context.Context, id int64, patch domain.TaskPatch) error {
	s.updating.Lock()
	defer s.updating.Unlock()

	current, err := s.store.GetTask(ctx, id)
	if err != nil {
		return err
	}
	now := s.now()
	next, statusLog, err := current.Apply(patch, now.Format(domain.DateLayout))
	if err != nil {
		return err
	}
	return s.changed(s.store.UpdateTask(ctx, next, statusLog, now))
}

// Delete 는 업무를 딸린 체크리스트 · 메모와 함께 지운다.
func (s *TaskService) Delete(ctx context.Context, id int64) error {
	return s.changed(s.store.DeleteTask(ctx, id))
}

// AddCheck 는 체크리스트에 단계를 더한다.
func (s *TaskService) AddCheck(ctx context.Context, taskID int64, text string) error {
	text, err := required(text)
	if err != nil {
		return err
	}
	return s.changed(s.store.AddCheck(ctx, taskID, text))
}

// SetCheckDone 은 단계를 끝냄 · 안 끝냄으로 바꾼다.
func (s *TaskService) SetCheckDone(ctx context.Context, checkID int64, done bool) error {
	return s.changed(s.store.SetCheckDone(ctx, checkID, done))
}

// DeleteCheck 는 단계 하나를 지운다.
func (s *TaskService) DeleteCheck(ctx context.Context, checkID int64) error {
	return s.changed(s.store.DeleteCheck(ctx, checkID))
}

// AddLog 는 오늘 날짜로 메모를 남긴다.
func (s *TaskService) AddLog(ctx context.Context, taskID int64, text string) error {
	text, err := required(text)
	if err != nil {
		return err
	}
	return s.changed(s.store.AddLog(ctx, taskID, text, s.now()))
}

// DeleteLog 는 메모 하나를 지운다.
func (s *TaskService) DeleteLog(ctx context.Context, logID int64) error {
	return s.changed(s.store.DeleteLog(ctx, logID))
}

// changed 는 저장이 성공했을 때만 모든 창에 알린다.
func (s *TaskService) changed(err error) error {
	if err == nil {
		s.notify.Emit(EventTasksChanged)
	}
	return err
}

func required(text string) (string, error) {
	if text = strings.TrimSpace(text); text == "" {
		return "", errors.New("내용이 비어 있습니다")
	}
	return text, nil
}
