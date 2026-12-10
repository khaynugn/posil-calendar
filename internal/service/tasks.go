package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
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

// Update 는 업무의 일부(제목 · 기간 · 상태 · 중요 · 칩 등)를 고친다. patch 에서 비운 항목은 그대로 둔다.
// 반복 날짜의 예외 건이면 고친 값에 따라 반복 전체 또는 그 날에만 적용한다 (updateOccurrence).
// 평범한 업무에 반복을 켜면 원본과 첫 날짜의 예외 건으로 나눈다 (store.StartSeries).
// 여러 줄을 고쳐도 트랜잭션 하나라, 중간에 실패하면 아무것도 바뀌지 않는다.
func (s *TaskService) Update(ctx context.Context, id int64, patch domain.TaskPatch) error {
	s.updating.Lock()
	defer s.updating.Unlock()

	now := s.now()
	err := s.store.InTx(ctx, func(st *store.Store) error {
		current, err := st.GetTask(ctx, id)
		if err != nil {
			return err
		}
		if current.SeriesID != 0 {
			return updateOccurrence(ctx, st, current, patch, now)
		}
		if err := apply(ctx, st, current, patch, now); err != nil {
			return err
		}
		if current.Repeat == domain.RepeatNone && patch.Repeat != nil && *patch.Repeat != domain.RepeatNone {
			return st.StartSeries(ctx, id, now)
		}
		return nil
	})
	return s.changed(err)
}

// apply 는 한 줄에 patch 를 적용해 저장한다.
func apply(ctx context.Context, st *store.Store, task domain.Task, patch domain.TaskPatch, now time.Time) error {
	next, statusLog, err := task.Apply(patch, now.Format(domain.DateLayout))
	if err != nil {
		return err
	}
	return st.UpdateTask(ctx, next, statusLog, now)
}

// updateOccurrence 는 반복 날짜의 예외 건(current)을 고친다.
//   - 반복 끄기: 이 날짜부터 반복을 끊고 이 건과 뒤쪽 예외 건은 평범한 업무로 남긴다. 나머지 값은 이 건에만 적용한다
//   - 반복 주기 바꾸기: 원본의 주기를 바꾼다
//   - 종류 · 제목 · 시각 · 알림 · 중요 · 칩: 원본과, 이 건 · 오늘 이후의 예외 건에 적용한다 (지난 건은 그때의 기록으로 둔다)
//   - 날짜 · 상태 · 멈춘 사유: 이 건에만 적용한다
func updateOccurrence(ctx context.Context, st *store.Store, current domain.Task, patch domain.TaskPatch, now time.Time) error {
	if patch.Repeat != nil && *patch.Repeat == domain.RepeatNone {
		if err := st.CutSeries(ctx, current.SeriesID, current.SeriesDate, true, now); err != nil {
			return err
		}
		patch.Repeat = nil
		current.SeriesID = 0
		return apply(ctx, st, current, patch, now)
	}
	series, err := st.GetTask(ctx, current.SeriesID)
	if err != nil {
		return err
	}
	seriesPatch, seriesOK, onePatch, oneOK := patch.SplitForSeries()
	if patch.Repeat != nil || seriesOK {
		seriesPatch.Repeat = patch.Repeat
		if err := apply(ctx, st, series, seriesPatch, now); err != nil {
			return err
		}
	}
	if seriesOK {
		today := now.Format(domain.DateLayout)
		targets, err := st.SeriesTasks(ctx, series.ID, today)
		if err != nil {
			return err
		}
		if current.SeriesDate < today { // 지난 날짜라도 고치고 있는 이 건에는 적용한다
			targets = append(targets, current)
		}
		for _, t := range targets {
			if err := apply(ctx, st, t, seriesPatch, now); err != nil {
				return err
			}
		}
	}
	if !oneOK {
		return nil
	}
	if seriesOK { // 위에서 이 건도 고쳤으므로 다시 읽는다
		if current, err = st.GetTask(ctx, current.ID); err != nil {
			return err
		}
	}
	return apply(ctx, st, current, onePatch, now)
}

// Occurrence 는 원본(seriesID)의 반복 날짜 date 를 예외 건으로 만들어 돌려준다. 이미 있으면 그 건을 돌려준다.
// 화면은 반복 날짜를 열거나 고치기 전에 이것을 불러 실제 업무로 바꾼다.
func (s *TaskService) Occurrence(ctx context.Context, seriesID int64, date string) (domain.Task, error) {
	s.updating.Lock()
	defer s.updating.Unlock()

	series, err := s.store.GetTask(ctx, seriesID)
	if err != nil {
		return domain.Task{}, err
	}
	settings, err := loadSettings(ctx, s.store)
	if err != nil {
		return domain.Task{}, err
	}
	if !slices.Contains(series.OccurrenceStarts(date, date, nil, settings.IsOffDay), date) {
		return domain.Task{}, fmt.Errorf("%s 은 이 반복의 날짜가 아닙니다", date)
	}
	id, err := s.store.CreateException(ctx, seriesID, date, series.OccurrenceDue(date), s.now())
	if err != nil {
		return domain.Task{}, err
	}
	s.notify.Emit(EventTasksChanged)
	return s.store.GetTask(ctx, id)
}

// 반복 날짜를 지우는 범위
const (
	DeleteOne       = "one"       // 이 날만
	DeleteFollowing = "following" // 이 날부터
	DeleteAll       = "all"       // 모든 반복
)

// DeleteOccurrence 는 반복 날짜의 예외 건(id)을 scope 만큼 지운다. 반복 날짜가 아니면 그 업무만 지운다.
func (s *TaskService) DeleteOccurrence(ctx context.Context, id int64, scope string) error {
	s.updating.Lock()
	defer s.updating.Unlock()

	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return err
	}
	if task.SeriesID == 0 {
		return s.changed(s.store.DeleteTask(ctx, id))
	}
	switch scope {
	case DeleteOne:
		err = s.store.SkipOccurrence(ctx, task.SeriesID, task.SeriesDate, id)
	case DeleteFollowing:
		err = s.store.CutSeries(ctx, task.SeriesID, task.SeriesDate, false, s.now())
	case DeleteAll:
		err = s.store.DeleteSeries(ctx, task.SeriesID)
	default:
		err = fmt.Errorf("알 수 없는 지우기 범위: %q", scope)
	}
	return s.changed(err)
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

// DuplicateTo 는 업무의 사본을 start ~ due 기간에 만든다 (달력에 끌어 놓고 「복사」를 고른 것).
// 사본 만들기와 기간 바꾸기를 한 트랜잭션으로 해서, 사본이 원래 날짜에 잠깐 나타났다 옮겨 가지 않게 한다.
// 반복 원본의 id 를 받으면 반복 없는 평범한 사본이 생기고 반복은 그대로다 (store.DuplicateTask).
func (s *TaskService) DuplicateTo(ctx context.Context, id int64, start, due string) error {
	now := s.now()
	return s.changed(s.store.InTx(ctx, func(st *store.Store) error {
		copied, err := st.DuplicateTask(ctx, id, now)
		if err != nil {
			return err
		}
		return apply(ctx, st, copied, domain.TaskPatch{Start: &start, Due: &due}, now)
	}))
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
