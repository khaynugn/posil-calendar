package shell

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"posil-calendar/internal/service"
)

// 이 파일은 서비스가 운영체제에 부탁하는 일을 맡는다 (service.System 구현).
// 운영체제마다 다른 것(시작 시 실행 · 폴더 열기 · 오류 창)은 system_windows.go · system_darwin.go 에 있다.

var _ service.System = (*Shell)(nil)

const (
	// HiddenFlag 는 시작 프로그램(Windows 시작 · Mac 로그인)으로 실행될 때 붙는 인자다. 「트레이에서 실행」이 켜져 있으면 창을 띄우지 않고 트레이에서 시작한다 (main.go).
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

// Notify 는 운영체제 알림을 띄운다. 알림을 누르면 본 창이 열려 실린 업무(없으면 오늘 날짜)를 보여 준다.
// 업무는 알림의 Data 에 글자로 싣는다 (Windows 는 알림 인자에, Mac 은 userInfo 에 넣었다가 누를 때 돌려준다).
func (s *Shell) Notify(n service.Notice) error {
	if !s.notices.ready {
		return errors.New("이 컴퓨터에서는 알림을 쓸 수 없습니다")
	}
	options := notifications.NotificationOptions{
		ID:    fmt.Sprintf("posil-%d", time.Now().UnixNano()),
		Title: n.Title,
		Body:  n.Body,
	}
	if n.TaskID != 0 {
		options.Data = map[string]any{"task": strconv.FormatInt(n.TaskID, 10), "date": n.Date}
	}
	err := s.notices.inner.SendNotification(options)
	if err != nil {
		return fmt.Errorf("알림: %w", err)
	}
	return nil
}

// Notices 는 Wails 의 알림 서비스를 감싼다.
// 알림 준비(레지스트리 등록)가 실패해도 프로그램은 떠야 하므로, 실패를 삼키고 "알림 없음" 상태로 둔다.
type Notices struct {
	inner   *notifications.NotificationService
	ready   bool
	onClick func(ShowTask)
}

// ServiceStartup 은 Wails 가 프로그램을 띄울 때 부른다.
func (n *Notices) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	if err := n.inner.ServiceStartup(ctx, options); err != nil {
		slog.Warn("알림을 쓸 수 없습니다. 알림 없이 계속합니다", "error", err)
		return nil
	}
	n.inner.OnNotificationResponse(func(r notifications.NotificationResult) { n.onClick(noticeTarget(r.Response.UserInfo)) })
	n.ready = true
	if isMac {
		// Mac 은 사용자가 허락해야 알림을 보낼 수 있다. 처음 한 번만 묻고, 그 뒤로는 정한 답을 돌려준다.
		// 묻는 창은 프로그램이 뜬 뒤에 나타나므로 기다리지 않는다.
		go func() {
			if ok, err := n.inner.RequestNotificationAuthorization(); !ok || err != nil {
				slog.Warn("알림을 허락받지 못했습니다. 알림이 뜨지 않습니다", "error", err)
			}
		}()
	}
	return nil
}

// noticeTarget 은 누른 알림의 Data 에서 업무를 꺼낸다. 없거나 읽지 못하면 빈 값(오늘 보기)이다.
func noticeTarget(data map[string]any) ShowTask {
	id, _ := data["task"].(string)
	date, _ := data["date"].(string)
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return ShowTask{}
	}
	return ShowTask{ID: n, Date: date}
}

// ServiceShutdown 은 Wails 가 프로그램을 끝낼 때 부른다.
func (n *Notices) ServiceShutdown() error {
	if !n.ready {
		return nil
	}
	return n.inner.ServiceShutdown()
}
