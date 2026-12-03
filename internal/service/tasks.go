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

// TaskService 는 업무를 다루는 API 다.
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

// List 는 모든 업무를 돌려준다.
func (s *TaskService) List(ctx context.Context) ([]domain.Task, error) {
	return s.store.ListTasks(ctx)
}

// Create 는 새 업무를 저장하고 모든 창에 알린다.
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
// 반복 업무를 끝내서 다음 건이 생겼으면 그 건의 시작일(YYYY-MM-DD)을 돌려준다. 화면이 알려 주는 데 쓴다. 안 생겼으면 빈 글자다.
func (s *TaskService) Update(ctx context.Context, id int64, patch domain.TaskPatch) (nextStart string, err error) {
	s.updating.Lock()
	defer s.updating.Unlock()

	current, err := s.store.GetTask(ctx, id)
	if err != nil {
		return "", err
	}
	now := s.now()
	today := now.Format(domain.DateLayout)
	next, statusLog, err := current.Apply(patch, today)
	if err != nil {
		return "", err
	}
	if err := s.store.UpdateTask(ctx, next, statusLog, now); err != nil {
		return "", err
	}
	// 고친 내용은 이미 저장됐으므로, 다음 건 만들기가 실패해도 화면은 다시 읽게 알린다.
	settings, err := loadSettings(ctx, s.store)
	if err == nil {
		nextStart, err = s.spawnNext(ctx, next, today, now, settings.IsOffDay)
	}
	s.notify.Emit(EventTasksChanged)
	return nextStart, err
}

// spawnNext 는 task 가 반복 업무이고 다음 건을 만들 때가 됐으면 만든다. 만들었으면 그 건의 시작일을, 아니면 빈 글자를 돌려준다.
func (s *TaskService) spawnNext(ctx context.Context, task domain.Task, today string, now time.Time, isOff func(string) bool) (string, error) {
	next, ok := task.NextOccurrence(today, isOff)
	if !ok {
		return "", nil
	}
	created, err := s.store.SpawnNext(ctx, task.ID, next, now)
	if err != nil || !created {
		return "", err
	}
	return next.Start, nil
}

// spawnDue 는 모든 반복 업무를 살펴, 기한이 지난 건의 다음 건을 만든다 (하루에 한 번, Maintenance 가 부른다).
func (s *TaskService) spawnDue(ctx context.Context) error {
	// Update 와 겹치면 고치기 전의 제목 · 날짜로 다음 건을 만들 수 있다. 같은 잠금을 쓴다.
	s.updating.Lock()
	defer s.updating.Unlock()

	now := s.now()
	today := now.Format(domain.DateLayout)
	created := false
	defer func() {
		if created {
			s.notify.Emit(EventTasksChanged)
		}
	}()
	settings, err := loadSettings(ctx, s.store)
	if err != nil {
		return err
	}
	// 새로 생긴 건은 시작일이 오늘 이후라서 다시 살필 필요가 없다. 한 바퀴면 된다.
	tasks, err := s.store.ListTasks(ctx)
	if err != nil {
		return err
	}
	for _, task := range tasks {
		nextStart, err := s.spawnNext(ctx, task, today, now, settings.IsOffDay)
		if err != nil {
			return err
		}
		created = created || nextStart != ""
	}
	return nil
}

// Duplicate 는 업무의 사본을 만들어 돌려준다. 무엇을 옮기는지는 store.DuplicateTask 에 적혀 있다.
func (s *TaskService) Duplicate(ctx context.Context, id int64) (domain.Task, error) {
	task, err := s.store.DuplicateTask(ctx, id, s.now())
	if err != nil {
		return domain.Task{}, err
	}
	s.notify.Emit(EventTasksChanged)
	return task, nil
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
