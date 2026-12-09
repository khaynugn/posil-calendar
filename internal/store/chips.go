package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"posil-calendar/internal/domain"
)

// ListChips 는 칩을 만든 순서대로 돌려준다.
func (s *Store) ListChips(ctx context.Context) ([]domain.Chip, error) {
	chips := []domain.Chip{}
	err := s.eachRow(ctx, "SELECT id, name, hue FROM chips ORDER BY sort, id", nil,
		func(scan func(...any) error) error {
			var c domain.Chip
			if err := scan(&c.ID, &c.Name, &c.Hue); err != nil {
				return err
			}
			chips = append(chips, c)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("태그 읽기: %w", err)
	}
	return chips, nil
}

// EnsureChip 은 같은 이름(띄어쓰기 · 대소문자 무시)의 칩이 있으면 그것을, 없으면 새로 만들어 돌려준다.
// created 는 이번에 새로 만들었는지를 알려준다.
func (s *Store) EnsureChip(ctx context.Context, name string, hue int) (chip domain.Chip, created bool, err error) {
	key := domain.ChipKey(name)
	err = s.withTx(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, "SELECT id, name, hue FROM chips WHERE key = ?", key)
		switch err := row.Scan(&chip.ID, &chip.Name, &chip.Hue); {
		case err == nil:
			return nil
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO chips (name, key, hue, sort) VALUES (?, ?, ?, (SELECT COALESCE(MAX(sort), 0) + 1 FROM chips))`,
			name, key, hue)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		chip, created = domain.Chip{ID: id, Name: name, Hue: hue}, true
		return nil
	})
	if err != nil {
		return domain.Chip{}, false, fmt.Errorf("태그 저장: %w", err)
	}
	return chip, created, nil
}

// SetChipHue 는 칩의 색을 바꾼다.
func (s *Store) SetChipHue(ctx context.Context, id int64, hue int) error {
	return s.execOne(ctx, "태그 색 바꾸기", `UPDATE chips SET hue = ? WHERE id = ?`, hue, id)
}

// DeleteChip 은 칩을 지운다. 그 칩을 달고 있던 업무에서는 칩만 떨어진다.
func (s *Store) DeleteChip(ctx context.Context, id int64) error {
	return s.execOne(ctx, "태그 지우기", `DELETE FROM chips WHERE id = ?`, id)
}
