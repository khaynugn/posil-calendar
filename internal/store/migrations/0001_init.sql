-- 첫 스키마. 날짜는 'YYYY-MM-DD' 글자로 저장한다.
CREATE TABLE tasks (
  id          INTEGER PRIMARY KEY,
  kind        TEXT    NOT NULL DEFAULT 'task'  CHECK (kind IN ('task', 'event')),
  title       TEXT    NOT NULL                 CHECK (length(trim(title)) > 0),
  start_date  TEXT,
  due_date    TEXT,
  time        TEXT    NOT NULL DEFAULT '',
  status      TEXT    NOT NULL DEFAULT 'todo'  CHECK (status IN ('todo', 'doing', 'hold', 'done')),
  priority    INTEGER NOT NULL DEFAULT 2       CHECK (priority BETWEEN 1 AND 3),
  hold_reason TEXT    NOT NULL DEFAULT '',
  repeat      TEXT    NOT NULL DEFAULT ''      CHECK (repeat IN ('', 'daily', 'weekly', 'monthly')),
  done_at     TEXT,
  created_at  TEXT    NOT NULL,
  updated_at  TEXT    NOT NULL,
  -- 날짜 둘은 함께 비거나 함께 있어야 하고, 시작이 마감보다 늦을 수 없다.
  CHECK ((start_date IS NULL) = (due_date IS NULL)),
  CHECK (start_date IS NULL OR start_date <= due_date)
);
CREATE INDEX idx_tasks_dates ON tasks (start_date, due_date);

CREATE TABLE chips (
  id   INTEGER PRIMARY KEY,
  name TEXT    NOT NULL,
  -- 띄어쓰기 · 대소문자를 무시한 이름. 같은 칩이 두 번 생기지 않게 한다.
  key  TEXT    NOT NULL UNIQUE,
  hue  INTEGER NOT NULL CHECK (hue BETWEEN 0 AND 359),
  sort INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE task_chips (
  task_id INTEGER NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
  chip_id INTEGER NOT NULL REFERENCES chips (id) ON DELETE CASCADE,
  pos     INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (task_id, chip_id)
);

CREATE TABLE checks (
  id      INTEGER PRIMARY KEY,
  task_id INTEGER NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
  text    TEXT    NOT NULL,
  done    INTEGER NOT NULL DEFAULT 0,
  pos     INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_checks_task ON checks (task_id, pos);

CREATE TABLE logs (
  id         INTEGER PRIMARY KEY,
  task_id    INTEGER NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
  date       TEXT    NOT NULL,
  text       TEXT    NOT NULL,
  auto       INTEGER NOT NULL DEFAULT 0,
  created_at TEXT    NOT NULL
);
CREATE INDEX idx_logs_task ON logs (task_id, date);

CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
