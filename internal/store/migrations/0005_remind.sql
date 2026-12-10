-- 항목 알림을 더한다. 시작 시각(없으면 마감 시각) 몇 분 전에 알릴지: -1 안 함, 0 정시, N 분 전.
-- 열을 맨 뒤에 붙이므로 옛 백업도 migrate 로 같은 열 순서가 된다 (backup.go copyDataTables).
ALTER TABLE tasks ADD COLUMN remind INTEGER NOT NULL DEFAULT -1;
