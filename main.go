// 포실 캘린더: 개인용 업무 관리 도구.
// main 은 각 층을 만들어 연결하기만 한다. 로직은 internal 아래에 있다.
//
//	shell(창 · 트레이 · 단축키) → service(화면이 부르는 API) → store(SQLite) → domain(규칙)
package main

import (
	"context"
	"embed"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"posil-calendar/internal/appdir"
	"posil-calendar/internal/service"
	"posil-calendar/internal/shell"
	"posil-calendar/internal/store"
)

// 화면(frontend/dist)을 실행 파일 안에 넣는다.
//
//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

const (
	appID = "com.posilcalendar.app"

	// 아침 요약 · 항목 알림 · 자동 백업을 살피는 간격
	maintenanceEvery = time.Minute
)

func main() {
	if err := run(); err != nil {
		// 콘솔이 없으므로 기록을 남기고, 사용자에게는 오류 창으로 이유를 알린다.
		slog.Error("실행 실패", "error", err)
		shell.ShowError("포실 캘린더를 시작할 수 없습니다", err.Error())
		os.Exit(1)
	}
}

func run() error {
	// 콘솔이 없는 프로그램이라 기록은 data/app.log 에 남긴다. Wails 내부 오류도 같은 곳에 적힌다.
	logFile, err := appdir.OpenLog("app.log")
	if err != nil {
		return err
	}
	defer logFile.Close()
	slog.SetDefault(slog.New(slog.NewTextHandler(logFile, nil)))
	// Wails 는 화면 파일 요청까지 모두 적어서, 경고 이상만 남기게 한다.
	wailsLogger := slog.New(slog.NewTextHandler(logFile, &slog.HandlerOptions{Level: slog.LevelWarn}))

	dbFile, err := appdir.DataFile("work.db")
	if err != nil {
		return err
	}
	backupDir, err := appdir.Dir("backup")
	if err != nil {
		return err
	}
	st, err := store.Open(dbFile)
	if err != nil {
		return err
	}
	defer st.Close()

	bus := &shell.Bus{}
	sh := shell.New()

	tasks := service.NewTaskService(st, bus)
	settings := service.NewSettingsService(st, bus, sh)
	backup := service.NewBackupService(st, settings, bus, sh, backupDir)
	keeper := service.NewMaintenance(st, tasks, backup, settings, sh)

	app := application.New(application.Options{
		Name:        "포실 캘린더",
		Description: "개인 업무 관리 도구",
		Logger:      wailsLogger,
		Services: []application.Service{
			application.NewService(tasks),
			application.NewService(service.NewChipService(st, bus)),
			application.NewService(settings),
			application.NewService(backup),
			application.NewService(service.NewExportService(st, sh)),
			application.NewService(service.NewCalendarService()),
			application.NewService(sh.Service()),
			application.NewService(sh.Notices()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: debugBrowserOptions(),
		// 이미 떠 있는데 다시 실행하면 새로 띄우지 않고 기존 창을 앞으로 가져온다.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               instanceID(),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { sh.ShowMain() },
		},
	})
	bus.Attach(app)

	current, err := settings.Get(app.Context())
	if err != nil {
		return err
	}
	err = sh.Start(app, appIcon, shell.StartOptions{
		Hotkey:      current.Hotkey,
		CloseToTray: current.CloseToTray,
		// 시작 프로그램(Windows 시작 · Mac 로그인)으로 실행한 경우: 「트레이에서 실행」이 켜져 있으면 창을 띄우지 않고 트레이에서 기다린다.
		Hidden: slices.Contains(os.Args[1:], shell.HiddenFlag) && current.StartHidden,
	})
	if err != nil {
		// 단축키 표기가 잘못된 경우다. 프로그램은 쓸 수 있으므로 기록만 남기고 계속한다.
		slog.Warn("전역 단축키 없이 시작합니다", "error", err)
	}
	slog.Info("시작", "data", dbFile, "hotkey", current.Hotkey)
	if current.AutoStart {
		// 실행 파일을 다른 폴더로 옮겼을 수 있으므로, 켤 때마다 지금 위치로 다시 적는다.
		if err := sh.SetAutoStart(true); err != nil {
			slog.Warn("시작 프로그램 등록을 고치지 못했습니다", "error", err)
		}
	}

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		// 단축키는 프로그램이 뜬 뒤에야 Windows 에 요청된다. 다른 프로그램이 이미 쓰는 조합이면 여기서 드러난다.
		if !sh.HotkeyActive(current.Hotkey) {
			slog.Warn("전역 단축키를 잡지 못했습니다", "hotkey", current.Hotkey)
			message := current.Hotkey + " 는 다른 프로그램이 쓰고 있습니다. 설정에서 다른 조합으로 바꿔 주세요."
			if err := sh.Notify(service.Notice{Title: "빠른 입력 단축키를 쓸 수 없습니다", Body: message}); err != nil {
				slog.Warn("단축키 문제를 알리지 못했습니다", "error", err)
			}
		}
		go runMaintenance(app.Context(), keeper)
	})
	return app.Run()
}

// runMaintenance 는 프로그램이 떠 있는 동안 때가 되면 하는 일(아침 요약 · 항목 알림 · 자동 백업)을 살핀다.
// 켜자마자 한 번 살피고, 그 뒤로는 일정한 간격으로 살핀다.
func runMaintenance(ctx context.Context, keeper *service.Maintenance) {
	ticker := time.NewTicker(maintenanceEvery)
	defer ticker.Stop()
	for {
		keeper.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// instanceID 는 "이미 떠 있는지"를 가리는 이름이다.
// 점검용으로 띄운 것은 이름을 달리해서, 평소 쓰는 프로그램이 떠 있어도 따로 뜨고 그 창을 건드리지 않는다.
func instanceID() string {
	if os.Getenv("POSIL_DEBUG_PORT") != "" {
		return appID + ".debug"
	}
	return appID
}

// debugBrowserOptions 는 개발 · 점검용이다. 환경 변수 POSIL_DEBUG_PORT 에 포트 번호를 주고 실행하면
// 그 포트로 화면에 개발자 도구나 자동 점검 스크립트를 붙일 수 있다. 평소 실행에는 영향이 없다.
func debugBrowserOptions() application.WindowsOptions {
	port := os.Getenv("POSIL_DEBUG_PORT")
	if _, err := strconv.Atoi(port); err != nil {
		return application.WindowsOptions{}
	}
	// 평소 쓰는 프로그램이 떠 있을 때도 점검용을 띄울 수 있어야 한다. 화면 엔진(WebView2)은 같은 저장 폴더를
	// 서로 다른 옵션으로 함께 쓸 수 없으므로, 점검용은 저장 폴더를 따로 둔다. (위치를 못 구하면 기본 폴더를 쓴다.)
	userData, _ := appdir.DataFile("webview-debug")
	return application.WindowsOptions{
		WebviewUserDataPath: userData,
		AdditionalBrowserArgs: []string{
			"--remote-debugging-port=" + port,
			"--disable-backgrounding-occluded-windows",
			"--disable-renderer-backgrounding",
		},
		// 창이 다른 창에 가려지면 WebView2 가 화면 갱신을 멈춘다. 그러면 점검 스크립트의 클릭이 끝없이 기다리므로,
		// 점검할 때만 "가려졌는지 계산"을 끈다.
		DisabledFeatures: []string{"CalculateNativeWinOcclusion"},
	}
}
