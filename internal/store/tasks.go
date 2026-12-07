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

// priority 칸은 예전 우선순위(1 높음 · 2 보통 · 3 낮음) 자리다. 지금은 중요 표시만 담아 1 이면 중요, 2 면 일반이다.
// 예전의 3(낮음)도 일반으로 읽는다. 칸을 그대로 쓰는 것은 SQLite 에서 칸을 바꾸려면 표를 다시 만들어야 해서다.
const taskColumns = `id, kind, title, COALESCE(start_date, ''), COALESCE(due_date, ''), time, due_time,
	status, priority = 1, hold_reason, repeat, COALESCE(done_at, '')`

// priorityOf 는 중요 표시를 priority 칸의 값으로 바꾼다 (taskColumns 설명 참고).
func priorityOf(important bool) int {
	if important {
		return 1
	}
	return 2
}

// ListTasks 는 모든 업무를 칩 · 체크리스트 · 메모와 함께 돌려준다.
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
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO tasks (kind, title, start_date, due_date, time, due_time, priority, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			in.Kind, in.Title, nullable(in.Start), nullable(in.Due), in.Time, in.DueTime, priorityOf(in.Important), stamp(now), stamp(now))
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

// UpdateTask 는 업무의 값과 칩 연결을 t 대로 고쳐 쓴다. 체크리스트 · 메모는 건드리지 않는다.
// statusLog 가 있으면 같은 트랜잭션에서 자동 기록으로 남긴다.
func (s *Store) UpdateTask(ctx context.Context, t domain.Task, statusLog string, now time.Time) error {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE tasks SET kind = ?, title = ?, start_date = ?, due_date = ?, time = ?, due_time = ?, status = ?, priority = ?,
			        hold_reason = ?, repeat = ?, done_at = ?, updated_at = ?
			  WHERE id = ?`,
			t.Kind, t.Title, nullable(t.Start), nullable(t.Due), t.Time, t.DueTime, t.Status, priorityOf(t.Important),
			t.HoldReason, t.Repeat, nullable(t.DoneAt), stamp(now), t.ID)
		if err != nil {
			return err
		}
		if err := mustAffect(res); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM task_chips WHERE task_id = ?`, t.ID); err != nil {
			return err
		}
		for pos, chipID := range t.ChipIDs {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO task_chips (task_id, chip_id, pos) VALUES (?, ?, ?)`, t.ID, chipID, pos); err != nil {
				return err
			}
		}
		if statusLog == "" {
			return nil
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO logs (task_id, date, text, auto, created_at) VALUES (?, ?, ?, 1, ?)`,
			t.ID, now.Format(domain.DateLayout), statusLog, stamp(now))
		return err
	})
	if err != nil {
		return fmt.Errorf("업무 %d 고치기: %w", t.ID, err)
	}
	return nil
}

// SpawnNext 는 반복 업무의 다음 건(next)을 저장하고, 앞 건(prevID)의 반복 표시를 끈다.
// 둘은 한 트랜잭션이다. 반복 표시가 두 건에 남으면 다음 건이 두 번 생기기 때문이다.
// 앞 건의 반복이 이미 꺼져 있으면(다른 요청이 먼저 만들었으면) 아무것도 하지 않고 created = false 를 돌려준다.
func (s *Store) SpawnNext(ctx context.Context, prevID int64, next domain.Task, now time.Time) (created bool, err error) {
	err = s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE tasks SET repeat = '', updated_at = ? WHERE id = ? AND repeat <> ''`, stamp(now), prevID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		res, err = tx.ExecContext(ctx,
			`INSERT INTO tasks (kind, title, start_date, due_date, time, due_time, status, priority, repeat, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			next.Kind, next.Title, nullable(next.Start), nullable(next.Due), next.Time, next.DueTime, next.Status, priorityOf(next.Important), next.Repeat,
			stamp(now), stamp(now))
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for pos, chipID := range next.ChipIDs {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO task_chips (task_id, chip_id, pos) VALUES (?, ?, ?)`, id, chipID, pos); err != nil {
				return err
			}
		}
		for pos, check := range next.Checks {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO checks (task_id, text, done, pos) VALUES (?, ?, 0, ?)`, id, check.Text, pos+1); err != nil {
				return err
			}
		}
		created = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("반복 업무의 다음 건 만들기 (앞 건 %d): %w", prevID, err)
	}
	return created, nil
}

// DuplicateTask 는 업무의 사본을 만들어 돌려준다. 없으면 ErrNotFound.
// 종류 · 제목 · 기간 · 시각 · 우선순위 · 칩 · 체크리스트(끝냄 표시까지) · 사용자가 적은 메모를 옮긴다.
// 상태는 대기로 돌아가고 반복은 꺼진다 (반복 표시가 두 건에 있으면 다음 건이 두 번 생긴다).
// 상태가 바뀐 자동 기록은 원본의 이력이라 옮기지 않는다.
func (s *Store) DuplicateTask(ctx context.Context, id int64, now time.Time) (domain.Task, error) {
	var copyID int64
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO tasks (kind, title, start_date, due_date, time, due_time, priority, created_at, updated_at)
			 SELECT kind, title, start_date, due_date, time, due_time, priority, ?, ? FROM tasks WHERE id = ?`,
			stamp(now), stamp(now), id)
		if err != nil {
			return err
		}
		if err := mustAffect(res); err != nil {
			return err
		}
		if copyID, err = res.LastInsertId(); err != nil {
			return err
		}
		for _, copyRows := range []string{
			`INSERT INTO task_chips (task_id, chip_id, pos) SELECT ?, chip_id, pos FROM task_chips WHERE task_id = ?`,
			`INSERT INTO checks (task_id, text, done, pos) SELECT ?, text, done, pos FROM checks WHERE task_id = ? ORDER BY pos, id`,
			`INSERT INTO logs (task_id, date, text, auto, created_at)
			 SELECT ?, date, text, 0, created_at FROM logs WHERE task_id = ? AND auto = 0 ORDER BY id`,
		} {
			if _, err := tx.ExecContext(ctx, copyRows, copyID, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.Task{}, fmt.Errorf("업무 %d 복제: %w", id, err)
	}
	return s.GetTask(ctx, copyID)
}

// DeleteTask 는 업무와 딸린 칩 연결 · 체크리스트 · 메모를 지운다.
func (s *Store) DeleteTask(ctx context.Context, id int64) error {
	return s.execOne(ctx, "업무 지우기", `DELETE FROM tasks WHERE id = ?`, id)
}

// AddCheck 는 체크리스트 맨 아래에 단계를 더한다.
func (s *Store) AddCheck(ctx context.Context, taskID int64, text string) error {
	return s.execOne(ctx, "단계 추가",
		`INSERT INTO checks (task_id, text, pos) VALUES (?, ?, (SELECT COALESCE(MAX(pos), 0) + 1 FROM checks WHERE task_id = ?))`,
		taskID, text, taskID)
}

// SetCheckDone 은 단계를 끝냄 · 안 끝냄으로 바꾼다.
func (s *Store) SetCheckDone(ctx context.Context, checkID int64, done bool) error {
	return s.execOne(ctx, "단계 고치기", `UPDATE checks SET done = ? WHERE id = ?`, done, checkID)
}

// DeleteCheck 는 단계 하나를 지운다.
func (s *Store) DeleteCheck(ctx context.Context, checkID int64) error {
	return s.execOne(ctx, "단계 지우기", `DELETE FROM checks WHERE id = ?`, checkID)
}

// AddLog 는 사용자가 적은 메모를 그 날짜로 남긴다.
func (s *Store) AddLog(ctx context.Context, taskID int64, text string, now time.Time) error {
	return s.execOne(ctx, "메모 추가",
		`INSERT INTO logs (task_id, date, text, auto, created_at) VALUES (?, ?, ?, 0, ?)`,
		taskID, now.Format(domain.DateLayout), text, stamp(now))
}

// DeleteLog 는 메모 하나를 지운다.
func (s *Store) DeleteLog(ctx context.Context, logID int64) error {
	return s.execOne(ctx, "메모 지우기", `DELETE FROM logs WHERE id = ?`, logID)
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
		if err := rows.Scan(&t.ID, &t.Kind, &t.Title, &t.Start, &t.Due, &t.Time, &t.DueTime,
			&t.Status, &t.Important, &t.HoldReason, &t.Repeat, &t.DoneAt); err != nil {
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
