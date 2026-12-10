package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"posil-calendar/internal/domain"
)

// ErrNotFound 는 찾는 대상이 없을 때 돌려준다.
var ErrNotFound = errors.New("대상을 찾을 수 없습니다")

// priority 칸은 예전 우선순위(1 높음 · 2 보통 · 3 낮음) 자리다. 지금은 중요 표시만 담아 1 이면 중요, 2 면 일반이다.
// 예전의 3(낮음)도 일반으로 읽는다. 칸을 그대로 쓰는 것은 SQLite 에서 칸을 바꾸려면 표를 다시 만들어야 해서다.
const taskColumns = `id, kind, title, COALESCE(start_date, ''), COALESCE(due_date, ''), time, due_time,
	status, priority = 1, hold_reason, repeat, COALESCE(done_at, ''),
	COALESCE(series_id, 0), COALESCE(series_date, ''), COALESCE(repeat_until, ''), remind`

// priorityOf 는 중요 표시를 priority 칸의 값으로 바꾼다 (taskColumns 설명 참고).
func priorityOf(important bool) int {
	if important {
		return 1
	}
	return 2
}

// ListTasks 는 모든 업무를 칩 · 체크리스트 · 메모와 함께 돌려준다.
func (s *Store) ListTasks(ctx context.Context) ([]domain.Task, error) {
	return s.queryTasks(ctx, "")
}

// SeriesTasks 는 원본(seriesID)의 예외 건 가운데 반복 날짜가 from 이후인 것들을 돌려준다.
func (s *Store) SeriesTasks(ctx context.Context, seriesID int64, from string) ([]domain.Task, error) {
	return s.queryTasks(ctx, "series_id = ? AND series_date >= ?", seriesID, from)
}

// GetTask 는 업무 한 건을 돌려준다. 없으면 ErrNotFound.
func (s *Store) GetTask(ctx context.Context, id int64) (domain.Task, error) {
	tasks, err := s.queryTasks(ctx, "id = ?", id)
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
			        hold_reason = ?, repeat = ?, done_at = ?, repeat_until = ?, remind = ?, updated_at = ?
			  WHERE id = ?`,
			t.Kind, t.Title, nullable(t.Start), nullable(t.Due), t.Time, t.DueTime, t.Status, priorityOf(t.Important),
			t.HoldReason, t.Repeat, nullable(t.DoneAt), nullable(t.RepeatUntil), t.Remind, stamp(now), t.ID)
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

// copySeriesRow 는 업무 한 줄(src)을 새 줄로 복사하고 칩 연결 · 체크리스트(모두 안 끝낸 상태로)를 함께 옮긴다.
// 상태는 대기로, 멈춘 사유 · 완료일은 비운다. 날짜 · 반복 · 원본 연결은 인자로 받은 값으로 적는다. 새 번호를 돌려준다.
func copySeriesRow(ctx context.Context, tx *sql.Tx, src int64, start, due string, repeat domain.Repeat, seriesID int64, seriesDate string, now time.Time) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO tasks (kind, title, start_date, due_date, time, due_time, remind, status, priority, repeat, series_id, series_date, created_at, updated_at)
		 SELECT kind, title, ?, ?, time, due_time, remind, 'todo', priority, ?, ?, ?, ?, ? FROM tasks WHERE id = ?`,
		nullable(start), nullable(due), repeat, nullableID(seriesID), nullable(seriesDate), stamp(now), stamp(now), src)
	if err != nil {
		return 0, err
	}
	if err := mustAffect(res); err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, copyChildren(ctx, tx, id, src, false)
}

// copyChildren 은 업무 src 의 칩 연결과 체크리스트를 dst 로 옮긴다. keepDone 이 아니면 단계를 모두 안 끝낸 상태로 옮긴다.
func copyChildren(ctx context.Context, tx *sql.Tx, dst, src int64, keepDone bool) error {
	done := "0"
	if keepDone {
		done = "done"
	}
	for _, copyRows := range []string{
		`INSERT INTO task_chips (task_id, chip_id, pos) SELECT ?, chip_id, pos FROM task_chips WHERE task_id = ?`,
		`INSERT INTO checks (task_id, text, done, pos) SELECT ?, text, ` + done + `, pos FROM checks WHERE task_id = ? ORDER BY pos, id`,
	} {
		if _, err := tx.ExecContext(ctx, copyRows, dst, src); err != nil {
			return err
		}
	}
	return nil
}

// CreateException 은 원본(series)의 반복 날짜 하나(시작일 start, 마감일 due)를 예외 건으로 만들고 번호를 돌려준다.
// 그 날짜의 예외 건이 이미 있으면 그 번호를 돌려준다.
func (s *Store) CreateException(ctx context.Context, seriesID int64, start, due string, now time.Time) (id int64, err error) {
	err = s.withTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT id FROM tasks WHERE series_id = ? AND series_date = ?`, seriesID, start).Scan(&id)
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		id, err = copySeriesRow(ctx, tx, seriesID, start, due, domain.RepeatNone, seriesID, start, now)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("반복 %d 의 %s 건 만들기: %w", seriesID, start, err)
	}
	return id, nil
}

// StartSeries 는 반복을 막 켠 업무(id, Repeat 가 켜진 평범한 업무)를 원본과 첫 날짜의 예외 건으로 나눈다.
// 같은 내용의 원본을 새로 만들고, 이 줄은 상태 · 체크리스트 · 메모를 지닌 채 첫 날짜의 예외 건이 된다.
// 그래서 상세에 열려 있던 번호는 그대로 쓸 수 있다.
func (s *Store) StartSeries(ctx context.Context, id int64, now time.Time) error {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var start, due string
		var repeat domain.Repeat
		if err := tx.QueryRowContext(ctx, `SELECT start_date, due_date, repeat FROM tasks WHERE id = ? AND repeat <> ''`, id).
			Scan(&start, &due, &repeat); err != nil {
			return err
		}
		seriesID, err := copySeriesRow(ctx, tx, id, start, due, repeat, 0, "", now)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE tasks SET series_id = ?, series_date = start_date, repeat = '', updated_at = ? WHERE id = ?`,
			seriesID, stamp(now), id)
		return err
	})
	if err != nil {
		return fmt.Errorf("업무 %d 반복 시작: %w", id, err)
	}
	return nil
}

// CutSeries 는 원본(series)의 반복을 from 의 앞날까지로 줄인다. from 이 첫 날짜 이하이면 원본을 지운다.
// from 이후의 예외 건은 keep 이면 평범한 업무로 남기고(반복 끄기), 아니면 함께 지운다(이 날부터 지우기).
func (s *Store) CutSeries(ctx context.Context, seriesID int64, from string, keep bool, now time.Time) error {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var err error
		if keep {
			_, err = tx.ExecContext(ctx, `UPDATE tasks SET series_id = NULL, series_date = NULL, updated_at = ? WHERE series_id = ? AND series_date >= ?`,
				stamp(now), seriesID, from)
		} else {
			_, err = tx.ExecContext(ctx, `DELETE FROM tasks WHERE series_id = ? AND series_date >= ?`, seriesID, from)
		}
		if err != nil {
			return err
		}
		// 첫 날짜부터 끊으면 남는 날짜가 없다. 원본을 지우면 앞쪽 예외 건은 평범한 업무로 남는다 (series_id ON DELETE SET NULL).
		res, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE id = ? AND start_date >= ?`, seriesID, from)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n > 0 {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE tasks SET repeat_until = ?, updated_at = ? WHERE id = ?`, domain.AddDays(from, -1), stamp(now), seriesID)
		return err
	})
	if err != nil {
		return fmt.Errorf("반복 %d 을 %s 에서 끊기: %w", seriesID, from, err)
	}
	return nil
}

// SkipOccurrence 는 원본(series)의 반복 날짜 date 를 지운다. 그 날짜의 예외 건(exceptionID, 없으면 0)도 함께 지운다.
func (s *Store) SkipOccurrence(ctx context.Context, seriesID int64, date string, exceptionID int64) error {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO repeat_skips (task_id, date) VALUES (?, ?)`, seriesID, date); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE id = ? AND series_id = ?`, exceptionID, seriesID)
		return err
	})
	if err != nil {
		return fmt.Errorf("반복 %d 의 %s 지우기: %w", seriesID, date, err)
	}
	return nil
}

// DeleteSeries 는 원본과 예외 건을 모두 지운다.
func (s *Store) DeleteSeries(ctx context.Context, seriesID int64) error {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE series_id = ?`, seriesID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, seriesID)
		if err != nil {
			return err
		}
		return mustAffect(res)
	})
	if err != nil {
		return fmt.Errorf("반복 %d 모두 지우기: %w", seriesID, err)
	}
	return nil
}

// DuplicateTask 는 업무의 사본을 만들어 돌려준다. 없으면 ErrNotFound.
// 종류 · 제목 · 기간 · 시각 · 알림 · 우선순위 · 칩 · 체크리스트(끝냄 표시까지) · 사용자가 적은 메모를 옮긴다.
// 상태는 대기로 돌아가고 반복 · 원본 연결은 옮기지 않는다 (반복 날짜의 사본도 평범한 업무가 된다).
// 상태가 바뀐 자동 기록은 원본의 이력이라 옮기지 않는다.
func (s *Store) DuplicateTask(ctx context.Context, id int64, now time.Time) (domain.Task, error) {
	var copyID int64
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO tasks (kind, title, start_date, due_date, time, due_time, remind, priority, created_at, updated_at)
			 SELECT kind, title, start_date, due_date, time, due_time, remind, priority, ?, ? FROM tasks WHERE id = ?`,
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
		if err := copyChildren(ctx, tx, copyID, id, true); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO logs (task_id, date, text, auto, created_at)
			 SELECT ?, date, text, 0, created_at FROM logs WHERE task_id = ? AND auto = 0 ORDER BY id`, copyID, id)
		return err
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

// queryTasks 는 업무와 딸린 것들을 읽는다. cond 가 비면 전부, 아니면 tasks 표에서 그 조건에 맞는 업무만.
// 딸린 표는 업무마다 따로 묻지 않고 표마다 한 번씩만 읽는다.
func (s *Store) queryTasks(ctx context.Context, cond string, args ...any) ([]domain.Task, error) {
	where, childWhere := "", ""
	if cond != "" {
		where = " WHERE " + cond
		childWhere = " WHERE task_id IN (SELECT id FROM tasks" + where + ")"
	}
	rows, err := s.q.QueryContext(ctx, "SELECT "+taskColumns+" FROM tasks"+where+" ORDER BY id", args...)
	if err != nil {
		return nil, fmt.Errorf("업무 읽기: %w", err)
	}
	defer rows.Close()

	tasks := []domain.Task{}
	for rows.Next() {
		t := domain.Task{ChipIDs: []int64{}, Checks: []domain.Check{}, Logs: []domain.Log{}, Skips: []string{}}
		if err := rows.Scan(&t.ID, &t.Kind, &t.Title, &t.Start, &t.Due, &t.Time, &t.DueTime,
			&t.Status, &t.Important, &t.HoldReason, &t.Repeat, &t.DoneAt, &t.SeriesID, &t.SeriesDate, &t.RepeatUntil, &t.Remind); err != nil {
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
	childArgs := args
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
		return nil, fmt.Errorf("업무의 태그 읽기: %w", err)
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
	err = s.eachRow(ctx, "SELECT task_id, date FROM repeat_skips"+childWhere+" ORDER BY task_id, date", childArgs,
		func(scan func(...any) error) error {
			var taskID int64
			var date string
			if err := scan(&taskID, &date); err != nil {
				return err
			}
			if t := byID[taskID]; t != nil {
				t.Skips = append(t.Skips, date)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("지운 반복 날짜 읽기: %w", err)
	}
	return tasks, nil
}

// eachRow 는 조회 결과의 줄마다 fn 을 부른다.
func (s *Store) eachRow(ctx context.Context, query string, args []any, fn func(scan func(...any) error) error) error {
	rows, err := s.q.QueryContext(ctx, query, args...)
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
