-- 마감 시각을 더한다. time 은 시작일의 시작 시각, due_time 은 마감일의 끝나는 시각이다 ("HH:MM", 없으면 빈 글자).
-- 열을 맨 뒤에 붙이므로 옛 백업도 migrate 로 같은 열 순서가 된다 (backup.go copyDataTables).
ALTER TABLE tasks ADD COLUMN due_time TEXT NOT NULL DEFAULT '';
