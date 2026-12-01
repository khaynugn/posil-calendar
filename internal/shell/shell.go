// Package shell 은 Windows 와 맞닿는 부분을 맡는다: 본 창, 빠른 입력 창, 트레이, 전역 단축키.
// 업무 규칙은 모른다.
package shell

import (
	"fmt"
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// 창에 보내는 이벤트 이름. 화면 쪽 frontend/src/lib/api/events.ts 와 같은 값이어야 한다.
const (
	EventQuickFocus = "quick:focus" // 본 창에게: 위쪽 입력 칸에 커서를 둬라
	EventQuickShown = "quick:shown" // 빠른 입력 창에게: 방금 화면에 나타났다
)

const (
	appTitle = "Work Planner"

	// 달력 옆에 오른쪽 칸(348px)이 있어서, 이 너비부터 머리 줄의 입력 칸이 한 줄에 들어간다.
	mainWidth, mainHeight       = 1600, 960
	mainMinWidth, mainMinHeight = 1180, 720

	// 빠른 입력 창은 투명한 창이고 그 안에 카드를 그린다.
	// 기한 달력 같은 팝업이 카드 아래로 뜨기 때문에 창 높이를 넉넉히 잡는다.
	quickWidth, quickHeight = 780, 560
	quickTopPercent         = 11 // 화면 위에서 몇 % 지점에 띄울지
)

// Shell 은 창과 트레이를 쥐고 있다.
type Shell struct {
	app   *application.App
	main  *application.WebviewWindow
	quick *application.WebviewWindow
}

// New 는 빈 Shell 을 만든다. 창은 Start 에서 만든다.
// (서비스 목록을 application.New 에 넘겨야 해서, 앱이 생기기 전에 Shell 이 먼저 있어야 한다.)
func New() *Shell { return &Shell{} }

// Start 는 창 · 트레이 · 전역 단축키를 만든다. application.New 직후, app.Run 전에 부른다.
func (s *Shell) Start(app *application.App, trayIcon []byte, hotkey string) error {
	s.app = app
	s.createMainWindow()
	s.createQuickWindow()
	s.createTray(trayIcon)
	if err := app.GlobalShortcut.Register(hotkey, s.onHotkey); err != nil {
		// 다른 프로그램이 이미 쓰는 조합이면 등록이 거절된다. 프로그램은 계속 쓸 수 있어야 하므로 멈추지 않는다.
		return fmt.Errorf("전역 단축키 %s 등록: %w", hotkey, err)
	}
	return nil
}

func (s *Shell) createMainWindow() {
	s.main = s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     appTitle,
		Width:     mainWidth,
		Height:    mainHeight,
		MinWidth:  mainMinWidth,
		MinHeight: mainMinHeight,
		// 제목 줄(검색 · 창 버튼)을 화면에서 직접 그린다. 끌어 옮기기와 가장자리 크기 조절은 Wails 런타임이 맡는다.
		Frameless:        true,
		BackgroundColour: application.NewRGB(242, 243, 245),
		URL:              "/",
	})
	// 창을 닫으면 끝내지 않고 트레이로 숨긴다. 끝내기는 트레이 메뉴에서 한다.
	s.main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		s.main.Hide()
		e.Cancel()
	})
}

func (s *Shell) createQuickWindow() {
	s.quick = s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:            "quick",
		Title:           appTitle + " 빠른 입력",
		Width:           quickWidth,
		Height:          quickHeight,
		Frameless:       true,
		AlwaysOnTop:     true,
		Hidden:          true,
		DisableResize:   true,
		HideOnFocusLost: true,
		BackgroundType:  application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
		},
		URL: "/quick.html",
	})
}

func (s *Shell) createTray(icon []byte) {
	tray := s.app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip(appTitle)

	menu := s.app.NewMenu()
	menu.Add("열기").OnClick(func(*application.Context) { s.ShowMain() })
	menu.Add("빠른 입력").OnClick(func(*application.Context) { s.ShowQuick() })
	menu.AddSeparator()
	menu.Add("끝내기").OnClick(func(*application.Context) { s.app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(s.ShowMain)
}

// onHotkey 는 전역 단축키가 눌렸을 때 불린다.
// 본 창을 보고 있으면 그 창의 입력 칸을 쓰고, 아니면(다른 프로그램을 쓰는 중이면) 빠른 입력 창을 띄운다.
func (s *Shell) onHotkey() {
	if s.main.IsVisible() && s.main.IsFocused() {
		s.main.EmitEvent(EventQuickFocus)
		return
	}
	s.ShowQuick()
}

// ShowMain 은 본 창을 앞으로 가져온다.
func (s *Shell) ShowMain() {
	s.main.Show()
	if s.main.IsMinimised() {
		s.main.UnMinimise()
	}
	s.main.Focus()
}

// ShowQuick 은 빠른 입력 창을 화면 위쪽 가운데에 띄운다.
func (s *Shell) ShowQuick() {
	if screen, err := s.quick.GetScreen(); err != nil {
		slog.Warn("빠른 입력 창 위치 계산 실패, 마지막 위치에 띄움", "error", err)
	} else if screen != nil {
		s.quick.SetRelativePosition((screen.WorkArea.Width-quickWidth)/2, screen.WorkArea.Height*quickTopPercent/100)
	}
	s.quick.Show()
	s.quick.Focus()
	s.quick.EmitEvent(EventQuickShown)
}

// HideQuick 은 빠른 입력 창을 숨긴다.
func (s *Shell) HideQuick() { s.quick.Hide() }
