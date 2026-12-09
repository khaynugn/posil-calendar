package shell

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	// Windows 를 켤 때 실행할 프로그램을 적는 레지스트리 자리 (사용자별, 관리자 권한이 필요 없다).
	autoStartKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	autoStartName = "PosilCalendar"
	// 이름을 Work Planner 에서 포실 캘린더로 바꾸기 전의 등록 이름. 남아 있으면 옛 exe 를 가리키므로 등록 · 해제할 때 함께 지운다.
	// ponytail: 옛 이름을 쓰던 PC 가 없어지면 지워도 된다.
	legacyAutoStartName = "WorkPlanner"
)

// SetAutoStart 는 Windows 를 켤 때 이 프로그램을 함께 실행하도록 등록하거나 등록을 지운다.
func (s *Shell) SetAutoStart(on bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, autoStartKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("시작 프로그램 등록: %w", err)
	}
	defer key.Close()
	if err := key.DeleteValue(legacyAutoStartName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		slog.Warn("옛 이름의 시작 프로그램 등록을 지우지 못했습니다", "error", err)
	}
	if !on {
		if err := key.DeleteValue(autoStartName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("시작 프로그램 등록 지우기: %w", err)
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("실행 파일 위치 확인: %w", err)
	}
	if err := key.SetStringValue(autoStartName, `"`+exe+`" `+HiddenFlag); err != nil {
		return fmt.Errorf("시작 프로그램 등록: %w", err)
	}
	return nil
}

// OpenFolder 는 탐색기로 폴더를 연다.
func (s *Shell) OpenFolder(dir string) error {
	// explorer.exe 에 경로를 인자로 넘기면 쉼표가 든 폴더 이름을 잘못 읽는다. Windows 의 "열기"에 맡긴다.
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return fmt.Errorf("폴더 열기: %w", err)
	}
	verb, _ := windows.UTF16PtrFromString("open") // 고정된 글자라 실패하지 않는다
	if err := windows.ShellExecute(0, verb, path, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("폴더 열기: %w", err)
	}
	return nil
}
