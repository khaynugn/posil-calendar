package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Settings 는 사용자 설정 전체다. 화면의 「백업 · 설정」에서 바꾼다.
type Settings struct {
	// 주 시작 요일: 0 일요일, 1 월요일
	WeekFirst int `json:"weekFirst"`
	// 달력 막대에서 주말 · 공휴일을 비우고 가는 선으로 잇는다
	SkipOffDays bool `json:"skipOffDays"`
	// 빠른 입력 전역 단축키 (예: "Alt+`", "Ctrl+Alt+Space")
	Hotkey string `json:"hotkey"`
	// 창을 닫으면 끝내지 않고 트레이로 숨긴다
	CloseToTray bool `json:"closeToTray"`
	// Windows 를 켤 때 함께 실행한다
	AutoStart bool `json:"autoStart"`
	// 매일 18:00 에 자동으로 백업한다
	AutoBackup bool `json:"autoBackup"`
	// 매일 09:00 에 오늘 기한과 기한 지난 업무를 알린다
	DueReminder bool `json:"dueReminder"`
	// 백업 폴더. 비어 있으면 실행 파일 옆 backup 폴더를 쓴다
	BackupDir string `json:"backupDir"`
}

// DefaultHotkey 는 처음 실행했을 때의 빠른 입력 단축키다.
// 한 손으로 누를 수 있고 Windows · VS Code · Chrome · Office 의 기본 단축키와 겹치지 않는 조합 (2026-12-03, 전에는 Ctrl+Alt+Space).
const DefaultHotkey = "Alt+`"

// DefaultSettings 는 한 번도 바꾸지 않았을 때의 설정이다.
// Windows 시작 시 실행은 레지스트리를 건드리므로 사용자가 직접 켤 때까지 꺼 둔다.
func DefaultSettings() Settings {
	return Settings{
		WeekFirst:   0,
		SkipOffDays: false, // 여러 날 막대는 주말 · 공휴일도 끊지 않고 쭉 잇는다 (2026-12-03, 전에는 켜짐)
		Hotkey:      DefaultHotkey,
		CloseToTray: true,
		AutoStart:   false,
		AutoBackup:  true,
		DueReminder: true,
	}
}

// Normalized 는 앞뒤 공백을 지운 사본을 돌려준다.
func (s Settings) Normalized() Settings {
	s.Hotkey = strings.TrimSpace(s.Hotkey)
	s.BackupDir = strings.TrimSpace(s.BackupDir)
	return s
}

// Validate 는 저장해도 되는 값인지 확인한다. 단축키가 실제로 등록되는지는 Windows 가 판단한다.
func (s Settings) Validate() error {
	if s.WeekFirst != 0 && s.WeekFirst != 1 {
		return fmt.Errorf("주 시작 요일은 0(일) 또는 1(월)이어야 합니다: %d", s.WeekFirst)
	}
	if s.Hotkey == "" {
		return errors.New("단축키가 비어 있습니다")
	}
	return nil
}
