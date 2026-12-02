-- 반복에 「매년」(yearly) 을 더한다.
-- SQLite 는 CHECK 제약을 고칠 수 없어서 표를 새로 만들어 옮긴다 (sqlite.org/lang_altertable.html 의 12단계 절차).
-- 외래 키는 migrate 가 이 파일을 돌리기 전에 끄고, 끝나기 전에 foreign_key_check 로 확인한다.
-- 열의 순서는 그대로 둔다. 백업 복원이 열 순서로 옮긴다 (backup.go copyDataTables).
CREATE TABLE tasks_new (
  id          INTEGER PRIMARY KEY,
  kind        TEXT    NOT NULL DEFAULT 'task'  CHECK (kind IN ('task', 'event')),
  title       TEXT    NOT NULL                 CHECK (length(trim(title)) > 0),
  start_date  TEXT,
  due_date    TEXT,
  time        TEXT    NOT NULL DEFAULT '',
  status      TEXT    NOT NULL DEFAULT 'todo'  CHECK (status IN ('todo', 'doing', 'hold', 'done')),
  priority    INTEGER NOT NULL DEFAULT 2       CHECK (priority BETWEEN 1 AND 3),
  hold_reason TEXT    NOT NULL DEFAULT '',
  repeat      TEXT    NOT NULL DEFAULT ''      CHECK (repeat IN ('', 'daily', 'weekly', 'monthly', 'yearly')),
  done_at     TEXT,
  created_at  TEXT    NOT NULL,
  updated_at  TEXT    NOT NULL,
  CHECK ((start_date IS NULL) = (due_date IS NULL)),
  CHECK (start_date IS NULL OR start_date <= due_date)
);
INSERT INTO tasks_new SELECT * FROM tasks;
DROP TABLE tasks;
ALTER TABLE tasks_new RENAME TO tasks;
CREATE INDEX idx_tasks_dates ON tasks (start_date, due_date);
