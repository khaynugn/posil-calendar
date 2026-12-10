// Package shell 은 운영체제(Windows · Mac)와 맞닿는 부분을 맡는다: 본 창, 빠른 입력 창, 트레이, 전역 단축키, 대화상자, 알림.
// 업무 규칙은 모른다.
package shell

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// 창에 보내는 이벤트 이름. 화면 쪽 frontend/src/lib/api/events.ts 와 같은 값이어야 한다.
const (
	EventQuickFocus = "quick:focus" // 본 창에게: 빠른 입력을 받아라 (달력 화면이면 위쪽 입력 칸, 아니면 빠른 입력 창)
	EventQuickShown = "quick:shown" // 빠른 입력 창에게: 방금 화면에 나타났다
	EventQuickAgain = "quick:again" // 빠른 입력 창에게: 이미 떠 있는데 또 불렸다 (단축키를 한 번 더 누름)
	EventShowToday  = "show:today"  // 본 창에게: 달력의 오늘을 보여라 (아침 요약 등 업무가 없는 알림을 눌렀을 때)
	EventShowTask   = "show:task"   // 본 창에게: 이 업무를 보여라 (항목 알림을 눌렀을 때). 값은 ShowTask
)

// ShowTask 는 EventShowTask 에 싣는 값이다. Date 는 그 건의 시작일(반복 원본이면 반복 날짜)이다.
type ShowTask struct {
	ID   int64  `json:"id"`
	Date string `json:"date"`
}

// isMac 은 Mac 에서 도는지다. Mac 은 창 버튼을 운영체제 것(왼쪽 위 신호등)으로 쓴다.
const isMac = runtime.GOOS == "darwin"

const (
	appTitle = "포실 캘린더"

	// 사용자가 맞춰 놓고 쓰던 창 크기다 (왼쪽 메뉴 208px, 오른쪽 칸 처음 너비 300px 를 뺀 나머지가 달력).
	mainWidth, mainHeight = 1300, 855
	// 최소 너비: 왼쪽 메뉴 208 + 달력 최소 770 + 오른쪽 칸 최소 280 + 오른쪽 여백 10.
	// 달력 최소 너비는 화면 쪽 MainWindow.svelte 에, 오른쪽 칸 최소 너비는 ui.svelte.ts 의 PANEL_WIDTH 에 있다.
	mainMinWidth, mainMinHeight = 1268, 720

	// 빠른 입력 창은 투명 창 위에 입력 카드를 그린다. 달력 같은 팝업은 카드 아래 투명한 자리에 뜬다.
	// 높이는 화면이 카드와 팝업 높이를 재서 맞춘다(FitQuick).
	// 너비 · 처음 높이는 두 줄 입력 카드(560 x 82)에 그림자 자리(위 12 · 양옆 18 · 아래 24, QuickWindow .card)를 더한 값이다.
	quickWidth, quickHeight        = 596, 118
	quickMinHeight, quickMaxHeight = 40, 720
	quickTopPercent                = 11 // 화면 위에서 몇 % 지점에 띄울지
)

// StartOptions 는 프로그램을 띄울 때의 사용자 설정이다.
type StartOptions struct {
	// 빠른 입력 전역 단축키
	Hotkey string
	// 창을 닫으면 끝내지 않고 트레이로 숨길지
	CloseToTray bool
	// 본 창을 띄우지 않고 트레이에서 시작할지 (Windows 시작 시 실행된 경우)
	Hidden bool
}

// Shell 은 창과 트레이를 쥐고 있다.
type Shell struct {
	app   *application.App
	main  *application.WebviewWindow
	quick *application.WebviewWindow

	closeToTray atomic.Bool
	notices     *Notices
}

// New 는 빈 Shell 을 만든다. 창은 Start 에서 만든다.
// (서비스 목록을 application.New 에 넘겨야 해서, 앱이 생기기 전에 Shell 이 먼저 있어야 한다.)
func New() *Shell {
	s := &Shell{}
	s.notices = &Notices{inner: notifications.New(), onClick: s.openNotice}
	return s
}

// Notices 는 Windows 알림을 준비하는 서비스다. application.New 의 서비스 목록에 넣는다.
func (s *Shell) Notices() *Notices { return s.notices }

// Start 는 창 · 트레이 · 전역 단축키를 만든다. application.New 직후, app.Run 전에 부른다.
func (s *Shell) Start(app *application.App, trayIcon []byte, options StartOptions) error {
	s.app = app
	s.closeToTray.Store(options.CloseToTray)
	s.createMainWindow(options.Hidden)
	s.createQuickWindow()
	s.createTray(trayIcon)
	if isMac {
		s.setupMac()
	}
	if err := app.GlobalShortcut.Register(options.Hotkey, s.onHotkey); err != nil {
		// 다른 프로그램이 이미 쓰는 조합이면 등록이 거절된다. 프로그램은 계속 쓸 수 있어야 하므로 멈추지 않는다.
		return fmt.Errorf("전역 단축키 %s 등록: %w", options.Hotkey, err)
	}
	return nil
}

func (s *Shell) createMainWindow(hidden bool) {
	s.main = s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     appTitle,
		Width:     mainWidth,
		Height:    mainHeight,
		MinWidth:  mainMinWidth,
		MinHeight: mainMinHeight,
		Hidden:    hidden,
		// 제목 줄(검색 · 창 버튼)을 화면에서 직접 그린다. 끌어 옮기기와 가장자리 크기 조절은 Wails 런타임이 맡는다.
		// Mac 은 테두리를 살리고 제목 줄만 투명하게 해서, 운영체제 창 버튼이 화면이 그린 제목 줄(52px) 왼쪽 위에 얹힌다.
		// 도구 막대를 까는 HiddenInset 계열은 제목 줄의 검색 칸 · 버튼 클릭을 가로챌 수 있어서 쓰지 않는다.
		Frameless: !isMac,
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHidden,
		},
		BackgroundColour: application.NewRGB(242, 243, 245),
		URL:              "/",
	})
	s.main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if s.closeToTray.Load() {
			// 끝내지 않고 트레이로 숨긴다. 끝내기는 트레이 메뉴에서 한다.
			s.main.Hide()
			e.Cancel()
			return
		}
		// 빠른 입력 창이 숨어 있어서, 본 창만 닫으면 프로그램이 트레이에 남는다. 그래서 직접 끝낸다.
		go s.app.Quit()
	})
}

// setupMac 은 Mac 에만 있는 것을 준비한다.
func (s *Shell) setupMac() {
	// 메뉴 막대: 앱(끝내기 Cmd+Q) · 편집(복사 · 붙여넣기) · 창.
	// Wails 기본 메뉴의 도움말은 본 창을 wails.io 로 바꿔 버려서 넣지 않는다.
	menu := s.app.NewMenu()
	menu.AddRole(application.AppMenu)
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)
	s.app.Menu.Set(menu)

	// 창을 닫아 숨긴 뒤 Dock 아이콘을 누르면 본 창만 다시 연다.
	// Wails 기본 처리는 숨은 창을 모두(빠른 입력 창까지) 띄우므로 여기서 막는다 (훅에서 Cancel 하면 기본 처리가 돌지 않는다).
	s.app.Event.RegisterApplicationEventHook(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
		e.Cancel()
		go s.ShowMain()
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
		// 창은 투명하고, 둥근 반투명 카드는 화면 쪽(QuickWindow.svelte)이 그린다.
		// Windows 아크릴(뒤 화면 흐림)은 창 사각형 전체에 칠해져 모서리를 8px 보다 둥글게 만들 수 없어서 쓰지 않는다.
		BackgroundType: application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar: true,
			// 창 장식을 켜면 Windows 가 투명 창 둘레에 그림자와 8px 모서리 틀을 그린다. 카드 모양만 보이게 끈다.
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
// 본 창을 보고 있으면 본 창에 맡기고(달력 화면이면 위쪽 입력 칸을 쓴다), 아니면 빠른 입력 창을 띄운다.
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

// openNotice 는 알림을 눌렀을 때 본 창을 앞으로 가져와, 알림에 실린 업무를 보여 준다. 업무가 없으면 달력의 오늘을 보여 준다.
func (s *Shell) openNotice(target ShowTask) {
	s.ShowMain()
	if target.ID == 0 {
		s.main.EmitEvent(EventShowToday)
		return
	}
	s.main.EmitEvent(EventShowTask, target)
}

// ShowQuick 은 빠른 입력 창을 화면 위쪽 가운데에 띄운다.
// 이미 떠 있으면 적던 글을 지우지 않도록 "또 불렸다"만 알린다.
func (s *Shell) ShowQuick() {
	if s.quick.IsVisible() {
		s.quick.Focus()
		s.quick.EmitEvent(EventQuickAgain)
		return
	}
	if screen, err := s.quick.GetScreen(); err != nil {
		slog.Warn("빠른 입력 창 위치 계산 실패, 마지막 위치에 띄움", "error", err)
	} else if screen != nil {
		s.quick.SetRelativePosition((screen.WorkArea.Width-quickWidth)/2, screen.WorkArea.Height*quickTopPercent/100)
	}
	s.quick.Show()
	s.quick.Focus()
	s.quick.EmitEvent(EventQuickShown)
}

// FitQuick 은 빠른 입력 창 높이를 화면이 잰 카드 높이에 맞춘다 (팝업을 펼치고 접을 때).
func (s *Shell) FitQuick(height int) {
	s.quick.SetSize(quickWidth, min(max(height, quickMinHeight), quickMaxHeight))
}

// HideQuick 은 빠른 입력 창을 숨긴다.
func (s *Shell) HideQuick() { s.quick.Hide() }
