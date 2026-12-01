// Work Planner: 개인용 업무 관리 도구.
// main 은 각 층을 만들어 연결하기만 한다. 로직은 internal 아래에 있다.
//
//	shell(창 · 트레이 · 단축키) → service(화면이 부르는 API) → store(SQLite) → domain(규칙)
package main

import (
	"embed"
	"log/slog"
	"os"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"

	"work-planner/internal/appdir"
	"work-planner/internal/service"
	"work-planner/internal/shell"
	"work-planner/internal/store"
)

// 화면(frontend/dist)을 실행 파일 안에 넣는다.
//
//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

const (
	appID         = "com.workplanner.app"
	defaultHotkey = "Ctrl+Alt+Space"
	settingHotkey = "hotkey"
)

func main() {
	if err := run(); err != nil {
		// 콘솔이 없으므로 기록을 남기고, 사용자에게는 오류 창으로 이유를 알린다.
		slog.Error("실행 실패", "error", err)
		shell.ShowError("Work Planner 를 시작할 수 없습니다", err.Error())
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
	st, err := store.Open(dbFile)
	if err != nil {
		return err
	}
	defer st.Close()

	bus := &shell.Bus{}
	sh := shell.New()

	app := application.New(application.Options{
		Name:        "Work Planner",
		Description: "개인 업무 관리 도구",
		Logger:      wailsLogger,
		Services: []application.Service{
			application.NewService(service.NewTaskService(st, bus)),
			application.NewService(service.NewChipService(st, bus)),
			application.NewService(sh.Service()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: debugBrowserOptions(),
		// 이미 떠 있는데 다시 실행하면 새로 띄우지 않고 기존 창을 앞으로 가져온다.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               appID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { sh.ShowMain() },
		},
	})
	bus.Attach(app)

	hotkey, err := st.GetSetting(app.Context(), settingHotkey, defaultHotkey)
	if err != nil {
		return err
	}
	if err := sh.Start(app, appIcon, hotkey); err != nil {
		// 단축키를 못 잡아도 프로그램은 쓸 수 있다. 기록만 남기고 계속한다.
		slog.Warn("전역 단축키 없이 시작합니다", "error", err)
	} else {
		slog.Info("시작", "data", dbFile, "hotkey", hotkey)
	}
	return app.Run()
}

// debugBrowserOptions 는 개발 · 점검용이다. 환경 변수 WORKPLANNER_DEBUG_PORT 에 포트 번호를 주고 실행하면
// 그 포트로 화면에 개발자 도구나 자동 점검 스크립트를 붙일 수 있다. 평소 실행에는 영향이 없다.
func debugBrowserOptions() application.WindowsOptions {
	port := os.Getenv("WORKPLANNER_DEBUG_PORT")
	if _, err := strconv.Atoi(port); err != nil {
		return application.WindowsOptions{}
	}
	return application.WindowsOptions{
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
