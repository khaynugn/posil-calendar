// Package shell 은 Windows 와 맞닿는 부분을 맡는다: 본 창, 빠른 입력 창, 트레이, 전역 단축키, 대화상자, 알림.
// 업무 규칙은 모른다.
package shell

import (
	"fmt"
	"log/slog"
	"sync/atomic"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// 창에 보내는 이벤트 이름. 화면 쪽 frontend/src/lib/api/events.ts 와 같은 값이어야 한다.
const (
	EventQuickFocus = "quick:focus" // 본 창에게: 빠른 입력을 받아라 (달력 화면이면 위쪽 입력 칸, 아니면 빠른 입력 창)
	EventQuickShown = "quick:shown" // 빠른 입력 창에게: 방금 화면에 나타났다
	EventQuickAgain = "quick:again" // 빠른 입력 창에게: 이미 떠 있는데 또 불렸다 (단축키를 한 번 더 누름)
	EventShowToday  = "show:today"  // 본 창에게: 달력의 오늘을 보여라 (기한 알림을 눌렀을 때)
)

const (
	appTitle = "Work Planner"

	// 사용자가 맞춰 놓고 쓰던 창 크기다. 이 너비에서는 달력 머리 줄이 두 줄로 놓인다
	// (왼쪽 메뉴 208px, 오른쪽 칸 처음 너비 348px 를 뺀 달력 폭이 980px 를 넘어야 한 줄이 된다).
	mainWidth, mainHeight = 1300, 855
	// 최소 너비: 왼쪽 메뉴 208 + 달력 최소 770 + 오른쪽 칸 최소 272 + 오른쪽 여백 10.
	// 달력 최소 너비는 화면 쪽 MainWindow.svelte 에, 오른쪽 칸 최소 너비는 ui.svelte.ts 의 PANEL_WIDTH 에 있다.
	mainMinWidth, mainMinHeight = 1260, 720

	// 빠른 입력 창은 창 자체가 입력 카드다. 뒤 화면이 뿌옇게 비치는 Windows 아크릴 효과는 창 사각형 전체에 칠해지므로,
	// 창을 카드 크기로 두고 달력 같은 팝업은 카드 안에서 아래로 펼친다. 높이는 화면이 카드 높이를 재서 맞춘다(FitQuick).
	quickWidth, quickHeight        = 640, 66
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
	s.notices = &Notices{inner: notifications.New(), onClick: s.showToday}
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
		Frameless:        true,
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
		BackgroundType:  application.BackgroundTypeTranslucent,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar: true,
			BackdropType:    application.Acrylic,
			// 아크릴 색은 Windows 테마를 따라 어두워질 수 있다. 화면은 밝은 색 기준이라 밝게 고정한다.
			Theme: application.Light,
			// 그림자는 Windows 가 그린다. 둥근 모서리는 roundCorners 로 따로 부탁한다 (화면 쪽 카드 모서리도 같은 8px).
		},
		// 창 장식을 켜면 Windows 가 시스템 메뉴의 닫기(x) 단추를 아크릴 위에 그린다. 닫기는 Esc · 바깥 누르기로 하므로 숨긴다.
		CloseButtonState:    application.ButtonHidden,
		MinimiseButtonState: application.ButtonHidden,
		MaximiseButtonState: application.ButtonHidden,
		URL:                 "/quick.html",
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

// showToday 는 본 창을 앞으로 가져와 달력의 오늘을 보여 준다 (기한 알림을 눌렀을 때).
func (s *Shell) showToday() {
	s.ShowMain()
	s.main.EmitEvent(EventShowToday)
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
	roundCorners(s.quick.NativeWindow())
	s.quick.Show()
	s.quick.Focus()
	s.quick.EmitEvent(EventQuickShown)
}

// roundCorners 는 Windows 11 에게 창 모서리를 둥글게(8px) 그려 달라고 한다.
// 아크릴 창은 기본으로 각진 채 그려진다. Windows 10 은 이 값을 모르고 무시한다.
// 둥근 정도는 Windows 가 정한 8px(ROUND) · 4px(ROUNDSMALL) 둘뿐이다.
func roundCorners(hwnd unsafe.Pointer) {
	const dwmwaWindowCornerPreference, dwmwcpRound = 33, 2
	if hwnd == nil {
		return
	}
	pref := uint32(dwmwcpRound)
	w32.DwmSetWindowAttribute(w32.HWND(hwnd), dwmwaWindowCornerPreference, unsafe.Pointer(&pref), unsafe.Sizeof(pref))
}

// FitQuick 은 빠른 입력 창 높이를 화면이 잰 카드 높이에 맞춘다 (팝업을 펼치거나 미리 보기 줄이 생길 때).
func (s *Shell) FitQuick(height int) {
	s.quick.SetSize(quickWidth, min(max(height, quickMinHeight), quickMaxHeight))
}

// HideQuick 은 빠른 입력 창을 숨긴다.
func (s *Shell) HideQuick() { s.quick.Hide() }
