package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// GetSetting 은 설정 값을 돌려준다. 저장된 적이 없으면 fallback 을 돌려준다.
func (s *Store) GetSetting(ctx context.Context, key, fallback string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return "", fmt.Errorf("설정 %s 읽기: %w", key, err)
	}
	return value, nil
}

// SetSetting 은 설정 값을 저장한다.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`,
		key, value)
	if err != nil {
		return fmt.Errorf("설정 %s 저장: %w", key, err)
	}
	return nil
}
