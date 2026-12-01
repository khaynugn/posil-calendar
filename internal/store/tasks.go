package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"work-planner/internal/domain"
)

// ErrNotFound 는 찾는 대상이 없을 때 돌려준다.
var ErrNotFound = errors.New("대상을 찾을 수 없습니다")

const taskColumns = `id, kind, title, COALESCE(start_date, ''), COALESCE(due_date, ''), time,
	status, priority, hold_reason, repeat, COALESCE(done_at, '')`

// ListTasks 는 모든 업무 · 일정을 칩 · 체크리스트 · 메모와 함께 돌려준다.
func (s *Store) ListTasks(ctx context.Context) ([]domain.Task, error) {
	return s.queryTasks(ctx, 0)
}

// GetTask 는 업무 한 건을 돌려준다. 없으면 ErrNotFound.
func (s *Store) GetTask(ctx context.Context, id int64) (domain.Task, error) {
	tasks, err := s.queryTasks(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	if len(tasks) == 0 {
		return domain.Task{}, fmt.Errorf("업무 %d: %w", id, ErrNotFound)
	}
	return tasks[0], nil
}

// CreateTask 는 업무와 칩 연결을 한 트랜잭션으로 저장한다.
func (s *Store) CreateTask(ctx context.Context, in domain.TaskInput, now time.Time) (domain.Task, error) {
	var id int64
	stamp := now.UTC().Format(time.RFC3339)
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO tasks (kind, title, start_date, due_date, time, priority, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			in.Kind, in.Title, nullable(in.Start), nullable(in.Due), in.Time, in.Priority, stamp, stamp)
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		for pos, chipID := range in.ChipIDs {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO task_chips (task_id, chip_id, pos) VALUES (?, ?, ?)`, id, chipID, pos); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.Task{}, fmt.Errorf("업무 저장: %w", err)
	}
	return s.GetTask(ctx, id)
}

// queryTasks 는 업무와 딸린 것들을 읽는다. only 가 0 이면 전부, 아니면 그 업무만.
// 딸린 표는 업무마다 따로 묻지 않고 표마다 한 번씩만 읽는다.
func (s *Store) queryTasks(ctx context.Context, only int64) ([]domain.Task, error) {
	where, args := "", []any{}
	if only != 0 {
		where, args = " WHERE id = ?", []any{only}
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+taskColumns+" FROM tasks"+where+" ORDER BY id", args...)
	if err != nil {
		return nil, fmt.Errorf("업무 읽기: %w", err)
	}
	defer rows.Close()

	tasks := []domain.Task{}
	for rows.Next() {
		t := domain.Task{ChipIDs: []int64{}, Checks: []domain.Check{}, Logs: []domain.Log{}}
		if err := rows.Scan(&t.ID, &t.Kind, &t.Title, &t.Start, &t.Due, &t.Time,
			&t.Status, &t.Priority, &t.HoldReason, &t.Repeat, &t.DoneAt); err != nil {
			return nil, fmt.Errorf("업무 읽기: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("업무 읽기: %w", err)
	}

	byID := make(map[int64]*domain.Task, len(tasks))
	for i := range tasks {
		byID[tasks[i].ID] = &tasks[i]
	}
	childWhere, childArgs := "", []any{}
	if only != 0 {
		childWhere, childArgs = " WHERE task_id = ?", []any{only}
	}
	err = s.eachRow(ctx, "SELECT task_id, chip_id FROM task_chips"+childWhere+" ORDER BY task_id, pos", childArgs,
		func(scan func(...any) error) error {
			var taskID, chipID int64
			if err := scan(&taskID, &chipID); err != nil {
				return err
			}
			if t := byID[taskID]; t != nil {
				t.ChipIDs = append(t.ChipIDs, chipID)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("업무의 칩 읽기: %w", err)
	}
	err = s.eachRow(ctx, "SELECT task_id, id, text, done FROM checks"+childWhere+" ORDER BY task_id, pos, id", childArgs,
		func(scan func(...any) error) error {
			var taskID int64
			var c domain.Check
			if err := scan(&taskID, &c.ID, &c.Text, &c.Done); err != nil {
				return err
			}
			if t := byID[taskID]; t != nil {
				t.Checks = append(t.Checks, c)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("체크리스트 읽기: %w", err)
	}
	err = s.eachRow(ctx, "SELECT task_id, id, date, text, auto FROM logs"+childWhere+" ORDER BY task_id, date, id", childArgs,
		func(scan func(...any) error) error {
			var taskID int64
			var l domain.Log
			if err := scan(&taskID, &l.ID, &l.Date, &l.Text, &l.Auto); err != nil {
				return err
			}
			if t := byID[taskID]; t != nil {
				t.Logs = append(t.Logs, l)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("메모 읽기: %w", err)
	}
	return tasks, nil
}

// eachRow 는 조회 결과의 줄마다 fn 을 부른다.
func (s *Store) eachRow(ctx context.Context, query string, args []any, fn func(scan func(...any) error) error) error {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}
