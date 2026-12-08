package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
)

// settingsKey 는 설정 전체를 JSON 한 덩어리로 넣어 두는 자리다.
const settingsKey = "settings"

// SettingsService 는 사용자 설정을 읽고 바꾸는 API 다.
type SettingsService struct {
	store  *store.Store
	notify Notifier
	system System

	// 바꾸기는 "읽고 → 고치고 → 쓰기"라서 한 번에 하나만 들여보낸다.
	changing sync.Mutex
}

func NewSettingsService(st *store.Store, notify Notifier, system System) *SettingsService {
	return &SettingsService{store: st, notify: notify, system: system}
}

// Get 은 지금 설정을 돌려준다. 저장된 적이 없는 항목은 기본값이다.
func (s *SettingsService) Get(ctx context.Context) (domain.Settings, error) {
	return loadSettings(ctx, s.store)
}

// loadSettings 는 저장된 설정을 읽는다. 업무 서비스도 쉬는 날 기준을 읽으려고 쓴다.
func loadSettings(ctx context.Context, st *store.Store) (domain.Settings, error) {
	settings := domain.DefaultSettings()
	raw, err := st.GetSetting(ctx, settingsKey, "")
	if err != nil || raw == "" {
		return settings, err
	}
	// 기본값 위에 덮어쓰므로, 나중에 항목이 늘어도 옛 저장 값에 없는 항목은 기본값으로 남는다.
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return domain.DefaultSettings(), fmt.Errorf("저장된 설정을 읽을 수 없습니다: %w", err)
	}
	return settings, nil
}

// Set 은 설정을 바꾼다. 단축키 · 시작 프로그램처럼 Windows 에 반영해야 하는 것은 여기서 함께 반영한다.
// 백업 폴더는 이 메서드로 바뀌지 않는다 (BackupService.ChooseFolder 로 고른다).
func (s *SettingsService) Set(ctx context.Context, next domain.Settings) error {
	return s.change(ctx, func(current domain.Settings) domain.Settings {
		next.BackupDir = current.BackupDir
		return next
	})
}

// change 는 지금 설정에 edit 를 적용해 저장한다.
func (s *SettingsService) change(ctx context.Context, edit func(current domain.Settings) domain.Settings) error {
	s.changing.Lock()
	defer s.changing.Unlock()

	current, err := s.Get(ctx)
	if err != nil {
		return err
	}
	next := edit(current).Normalized()
	if err := next.Validate(); err != nil {
		return err
	}
	// 거절될 수 있는 것(다른 프로그램이 쓰는 단축키 등)을 먼저 반영하고, 성공한 뒤에 저장한다.
	if next.Hotkey != current.Hotkey {
		if err := s.system.SetHotkey(current.Hotkey, next.Hotkey); err != nil {
			return err
		}
	}
	if next.AutoStart != current.AutoStart {
		if err := s.system.SetAutoStart(next.AutoStart); err != nil {
			return err
		}
	}
	if next.CloseToTray != current.CloseToTray {
		s.system.SetCloseToTray(next.CloseToTray)
	}

	raw, err := json.Marshal(next)
	if err != nil {
		return fmt.Errorf("설정 저장: %w", err)
	}
	if err := s.store.SetSetting(ctx, settingsKey, string(raw)); err != nil {
		return err
	}
	s.notify.Emit(EventSettingsChanged)
	return nil
}
