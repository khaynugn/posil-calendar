package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Settings 는 사용자 설정 전체다. 화면의 「설정」에서 바꾼다.
type Settings struct {
	// 주 시작 요일: 0 일요일, 1 월요일
	WeekFirst int `json:"weekFirst"`
	// 쉬는 요일: 0 일요일 ~ 6 토요일. 매일 반복이 건너뛴다
	OffWeekdays []int `json:"offWeekdays"`
	// 공휴일도 쉬는 날로 친다
	HolidaysOff bool `json:"holidaysOff"`
	// 빠른 입력 전역 단축키 (예: "Alt+`", "Ctrl+Alt+Space")
	Hotkey string `json:"hotkey"`
	// 창을 닫으면 끝내지 않고 트레이로 숨긴다
	CloseToTray bool `json:"closeToTray"`
	// Windows 를 켤 때 함께 실행한다
	AutoStart bool `json:"autoStart"`
	// 함께 실행될 때(--hidden) 창 없이 트레이에서 시작한다. 끄면 창을 띄운다
	StartHidden bool `json:"startHidden"`
	// 매일 18:00 에 자동으로 백업한다
	AutoBackup bool `json:"autoBackup"`
	// 아침 요약: 05:00 뒤 사용자가 자리에 있는 첫 순간(그날 처음 켤 때 · 깨울 때 · 처음 만질 때) 오늘 할 일 · 일정과 기한 지난 업무를 알린다.
	// 저장 이름은 옛 「기한 알림」 그대로다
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
		OffWeekdays: []int{0, 6},
		HolidaysOff: true,
		Hotkey:      DefaultHotkey,
		CloseToTray: true,
		AutoStart:   false,
		StartHidden: true,
		AutoBackup:  true,
		DueReminder: true,
	}
}

// Normalized 는 앞뒤 공백을 지운 사본을 돌려준다.
func (s Settings) Normalized() Settings {
	s.Hotkey = strings.TrimSpace(s.Hotkey)
	s.BackupDir = strings.TrimSpace(s.BackupDir)
	// 순서 · 중복을 정리하고, 하나도 고르지 않았으면 null 이 아닌 빈 목록으로 저장한다 (화면은 배열로 읽는다).
	s.OffWeekdays = append([]int{}, slices.Compact(slices.Sorted(slices.Values(s.OffWeekdays)))...)
	return s
}

// IsOffDay 는 쉬는 날(쉬는 요일, 또는 HolidaysOff 일 때 공휴일)인지 알려준다.
// 화면의 offDayChecker(frontend/src/lib/core/holidays.ts)가 같은 기준이다.
func (s Settings) IsOffDay(date string) bool {
	day, err := time.Parse(DateLayout, date)
	if err != nil {
		return false
	}
	return slices.Contains(s.OffWeekdays, int(day.Weekday())) || (s.HolidaysOff && HolidayName(date) != "")
}

// Validate 는 저장해도 되는 값인지 확인한다. 단축키가 실제로 등록되는지는 Windows 가 판단한다.
func (s Settings) Validate() error {
	if s.WeekFirst != 0 && s.WeekFirst != 1 {
		return fmt.Errorf("주 시작 요일은 0(일) 또는 1(월)이어야 합니다: %d", s.WeekFirst)
	}
	for _, d := range s.OffWeekdays {
		if d < 0 || d > 6 {
			return fmt.Errorf("쉬는 요일은 0(일)부터 6(토)까지여야 합니다: %d", d)
		}
	}
	if s.Hotkey == "" {
		return errors.New("단축키가 비어 있습니다")
	}
	return nil
}
