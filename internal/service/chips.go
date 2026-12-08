package service

import (
	"context"
	"strings"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
)

// ChipService 는 칩을 다루는 API 다.
type ChipService struct {
	store  *store.Store
	notify Notifier
}

func NewChipService(st *store.Store, notify Notifier) *ChipService {
	return &ChipService{store: st, notify: notify}
}

// List 는 모든 칩을 돌려준다.
func (s *ChipService) List(ctx context.Context) ([]domain.Chip, error) {
	return s.store.ListChips(ctx)
}

// Ensure 는 같은 이름의 칩이 있으면 그것을, 없으면 새로 만들어 돌려준다.
// 입력 칸에 "#새칩" 이라고 적었을 때 쓴다.
func (s *ChipService) Ensure(ctx context.Context, name string, hue int) (domain.Chip, error) {
	name = strings.TrimSpace(name)
	if err := domain.ValidateChip(name, hue); err != nil {
		return domain.Chip{}, err
	}
	chip, created, err := s.store.EnsureChip(ctx, name, hue)
	if err != nil {
		return domain.Chip{}, err
	}
	if created {
		s.notify.Emit(EventChipsChanged)
	}
	return chip, nil
}

// SetHue 는 칩의 색을 바꾼다. 막대 색은 칩 목록에서 읽으므로 칩 목록만 다시 읽게 알린다.
func (s *ChipService) SetHue(ctx context.Context, id int64, hue int) error {
	if err := domain.ValidateHue(hue); err != nil {
		return err
	}
	if err := s.store.SetChipHue(ctx, id, hue); err != nil {
		return err
	}
	s.notify.Emit(EventChipsChanged)
	return nil
}

// Delete 는 칩을 지운다. 그 칩을 달고 있던 업무에서도 칩이 떨어지므로 업무 목록도 다시 읽게 알린다.
func (s *ChipService) Delete(ctx context.Context, id int64) error {
	if err := s.store.DeleteChip(ctx, id); err != nil {
		return err
	}
	s.notify.Emit(EventChipsChanged)
	s.notify.Emit(EventTasksChanged)
	return nil
}
