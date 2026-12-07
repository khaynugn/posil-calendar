-- 반복을 「원본 한 건 + 규칙」으로 바꾼다 (internal/domain/repeat.go).
--   series_id    예외 건이면 원본 번호. 원본이 지워지면 예외 건은 평범한 업무로 남는다
--   series_date  예외 건이 원래 있던 반복 날짜. 원본 하나에 날짜마다 예외 건은 하나뿐이다
--   repeat_until 원본의 마지막 반복 날짜 (「이 날부터 지우기」 · 반복 끄기)
--   repeat_skips 원본에서 지운 반복 날짜 (「이 날만 지우기」)
-- 열을 맨 뒤에 붙이므로 옛 백업도 migrate 로 같은 열 순서가 된다 (backup.go copyDataTables).
ALTER TABLE tasks ADD COLUMN series_id INTEGER REFERENCES tasks (id) ON DELETE SET NULL;
ALTER TABLE tasks ADD COLUMN series_date TEXT;
ALTER TABLE tasks ADD COLUMN repeat_until TEXT;
CREATE UNIQUE INDEX idx_tasks_series ON tasks (series_id, series_date);

CREATE TABLE repeat_skips (
  task_id INTEGER NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
  date    TEXT    NOT NULL,
  PRIMARY KEY (task_id, date)
);

-- 지금까지의 반복 건(반복의 "지금 건")은 상태 · 체크리스트 · 메모를 지닌 채 그 날짜의 예외 건이 되고,
-- 같은 내용의 원본을 새로 만든다. 새 원본과 옛 줄을 잇는 동안 series_date 에 옛 번호를 잠시 적어 둔다.
INSERT INTO tasks (kind, title, start_date, due_date, time, due_time, status, priority, hold_reason, repeat, done_at, created_at, updated_at, series_date)
SELECT kind, title, start_date, due_date, time, due_time, 'todo', priority, '', repeat, NULL, created_at, updated_at, 'old:' || id
  FROM tasks WHERE repeat <> '';
INSERT INTO task_chips (task_id, chip_id, pos)
SELECT n.id, c.chip_id, c.pos FROM tasks n JOIN task_chips c ON n.series_date = 'old:' || c.task_id;
INSERT INTO checks (task_id, text, done, pos)
SELECT n.id, c.text, 0, c.pos FROM tasks n JOIN checks c ON n.series_date = 'old:' || c.task_id;
UPDATE tasks
   SET series_id = (SELECT n.id FROM tasks n WHERE n.series_date = 'old:' || tasks.id), series_date = start_date, repeat = ''
 WHERE repeat <> '' AND series_date IS NULL;
UPDATE tasks SET series_date = NULL WHERE series_date LIKE 'old:%';
