package shell

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"posil-calendar/internal/service"
)

// 이 파일은 서비스가 Windows 에 부탁하는 일을 맡는다 (service.System 구현).

var _ service.System = (*Shell)(nil)

const (
	// Windows 를 켤 때 실행할 프로그램을 적는 레지스트리 자리 (사용자별, 관리자 권한이 필요 없다).
	autoStartKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	autoStartName = "PosilCalendar"
	// 이름을 Work Planner 에서 포실 캘린더로 바꾸기 전의 등록 이름. 남아 있으면 옛 exe 를 가리키므로 등록 · 해제할 때 함께 지운다.
	// ponytail: 옛 이름을 쓰던 PC 가 없어지면 지워도 된다.
	legacyAutoStartName = "WorkPlanner"

	// HiddenFlag 는 시작 프로그램으로 실행될 때 붙는 인자다. 창을 띄우지 않고 트레이에서 시작한다.
	HiddenFlag = "--hidden"

	cancelLabel = "취소"

	// 파일 대화상자를 취소했을 때 Wails 가 돌려주는 오류의 글이다.
	// 그 오류 값이 Wails 의 internal 패키지에 있어서 errors.Is 로 비교할 수 없어 글자로 비교한다.
	dialogCancelled = "cancelled by user"
)

// SetHotkey 는 빠른 입력 전역 단축키를 바꾼다. 새 단축키를 먼저 잡고, 잡힌 뒤에 옛 단축키를 놓는다.
func (s *Shell) SetHotkey(old, new string) error {
	if err := s.app.GlobalShortcut.Register(new, s.onHotkey); err != nil {
		slog.Warn("전역 단축키 등록 실패", "hotkey", new, "error", err)
		return fmt.Errorf("단축키 %s 를 쓸 수 없습니다. 다른 프로그램이 쓰고 있는 조합일 수 있습니다", new)
	}
	if err := s.app.GlobalShortcut.Unregister(old); err != nil {
		// 시작할 때 옛 단축키를 잡지 못했던 경우다. 새 단축키는 잡혔으므로 계속한다.
		slog.Warn("옛 전역 단축키를 놓지 못했습니다", "hotkey", old, "error", err)
	}
	return nil
}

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

// SetCloseToTray 는 창을 닫을 때 트레이로 숨길지(true) 프로그램을 끝낼지(false)를 정한다.
func (s *Shell) SetCloseToTray(on bool) { s.closeToTray.Store(on) }

// HotkeyActive 는 그 전역 단축키가 지금 잡혀 있는지 알려준다.
// 시작할 때의 등록은 프로그램이 뜬 뒤에야 Windows 에 요청되므로, 잡혔는지는 뜬 뒤에 이걸로 확인한다.
func (s *Shell) HotkeyActive(hotkey string) bool {
	return s.app.GlobalShortcut.IsRegistered(hotkey)
}

// PickFolder 는 폴더를 고르게 한다. 취소하면 ok 가 false 다.
func (s *Shell) PickFolder(title, startDir string) (string, bool, error) {
	dir, err := s.app.Dialog.OpenFile().
		SetTitle(title).
		SetDirectory(existing(startDir)).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		AttachToWindow(s.main).
		PromptForSingleSelection()
	return picked(dir, err)
}

// PickOpenFile 은 열 파일을 고르게 한다. 취소하면 ok 가 false 다.
func (s *Shell) PickOpenFile(title, startDir string, filter service.FileFilter) (string, bool, error) {
	file, err := s.app.Dialog.OpenFile().
		SetTitle(title).
		SetDirectory(existing(startDir)).
		AddFilter(filter.Name, filter.Pattern).
		AttachToWindow(s.main).
		PromptForSingleSelection()
	return picked(file, err)
}

// PickSaveFile 은 저장할 곳을 고르게 한다. 취소하면 ok 가 false 다.
func (s *Shell) PickSaveFile(title, name string, filter service.FileFilter) (string, bool, error) {
	file, err := s.app.Dialog.SaveFile().
		SetMessage(title).
		SetFilename(name).
		AddFilter(filter.Name, filter.Pattern).
		AttachToWindow(s.main).
		PromptForSingleSelection()
	return picked(file, err)
}

// picked 는 대화상자의 결과를 (경로, 골랐는지, 오류)로 바꾼다. 취소는 오류가 아니다.
func picked(path string, err error) (string, bool, error) {
	if err != nil {
		if err.Error() == dialogCancelled {
			return "", false, nil
		}
		return "", false, fmt.Errorf("파일 고르기 창: %w", err)
	}
	return path, path != "", nil
}

// existing 은 폴더가 실제로 있으면 그대로, 없으면 빈 글자를 돌려준다.
// 없는 폴더를 시작 위치로 주면 대화상자가 아예 열리지 않는다. 연결이 끊긴 NAS 폴더를 다른 곳으로 바꾸려 할 때가 그렇다.
func existing(dir string) string {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return ""
	}
	return dir
}

// Confirm 은 되돌리기 어려운 일을 하기 전에 묻는다. 사용자가 okLabel 버튼을 눌렀을 때만 true 다.
// Enter 나 Esc 를 무심코 눌러도 진행되지 않도록 기본 버튼은 「취소」다.
func (s *Shell) Confirm(title, message, okLabel string) bool {
	confirmed := false
	dialog := s.app.Dialog.Question().SetTitle(title).SetMessage(message).AttachToWindow(s.main)
	dialog.AddButton(okLabel).OnClick(func() { confirmed = true })
	cancel := dialog.AddButton(cancelLabel)
	dialog.SetDefaultButton(cancel)
	dialog.SetCancelButton(cancel)
	dialog.Show() // 버튼을 누를 때까지 기다린다
	return confirmed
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

// Notify 는 Windows 알림을 띄운다. 알림을 누르면 본 창이 오늘 날짜로 열린다.
func (s *Shell) Notify(title, body string) error {
	if !s.notices.ready {
		return errors.New("이 PC 에서는 Windows 알림을 쓸 수 없습니다")
	}
	err := s.notices.inner.SendNotification(notifications.NotificationOptions{
		ID:    fmt.Sprintf("posil-%d", time.Now().UnixNano()),
		Title: title,
		Body:  body,
	})
	if err != nil {
		return fmt.Errorf("Windows 알림: %w", err)
	}
	return nil
}

// Notices 는 Wails 의 알림 서비스를 감싼다.
// 알림 준비(레지스트리 등록)가 실패해도 프로그램은 떠야 하므로, 실패를 삼키고 "알림 없음" 상태로 둔다.
type Notices struct {
	inner   *notifications.NotificationService
	ready   bool
	onClick func()
}

// ServiceStartup 은 Wails 가 프로그램을 띄울 때 부른다.
func (n *Notices) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	if err := n.inner.ServiceStartup(ctx, options); err != nil {
		slog.Warn("Windows 알림을 쓸 수 없습니다. 기한 알림 없이 계속합니다", "error", err)
		return nil
	}
	n.inner.OnNotificationResponse(func(notifications.NotificationResult) { n.onClick() })
	n.ready = true
	return nil
}

// ServiceShutdown 은 Wails 가 프로그램을 끝낼 때 부른다.
func (n *Notices) ServiceShutdown() error {
	if !n.ready {
		return nil
	}
	return n.inner.ServiceShutdown()
}
