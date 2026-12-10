package shell

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// IdleTime 은 마지막 키보드 · 마우스 입력 뒤로 지난 시간이다. 알 수 없으면 0 이다.
// ponytail: ioreg 를 실행해 읽는다. 아침 요약을 기다리는 동안 1분에 한 번만 부르므로 충분하다.
func (s *Shell) IdleTime() time.Duration {
	out, err := exec.Command("ioreg", "-c", "IOHIDSystem").Output()
	if err != nil {
		return 0
	}
	_, rest, ok := strings.Cut(string(out), `"HIDIdleTime" = `)
	if !ok {
		return 0
	}
	line, _, _ := strings.Cut(rest, "\n")
	ns, err := strconv.ParseInt(strings.TrimSpace(line), 10, 64)
	if err != nil {
		return 0
	}
	return time.Duration(ns)
}

// launchAgentID 는 로그인할 때 실행할 프로그램을 적는 파일(~/Library/LaunchAgents/<이름>.plist)의 이름이다.
const launchAgentID = "com.posilcalendar.app"

// launchAgent 는 로그인할 때 이 프로그램을 HiddenFlag 를 붙여 실행하게 하는 설정 파일 내용이다. 창을 숨길지는 「메뉴 막대에서 실행」 설정이 정한다.
const launchAgent = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`

// SetAutoStart 는 Mac 에 로그인할 때 이 프로그램을 함께 실행하도록 등록하거나 등록을 지운다.
func (s *Shell) SetAutoStart(on bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("로그인 항목 등록: %w", err)
	}
	file := filepath.Join(home, "Library", "LaunchAgents", launchAgentID+".plist")
	if !on {
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("로그인 항목 지우기: %w", err)
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("실행 파일 위치 확인: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("로그인 항목 등록: %w", err)
	}
	content := fmt.Sprintf(launchAgent, launchAgentID, xmlText(exe), HiddenFlag)
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		return fmt.Errorf("로그인 항목 등록: %w", err)
	}
	return nil
}

// OpenFolder 는 Finder 로 폴더를 연다.
func (s *Shell) OpenFolder(dir string) error {
	if err := exec.Command("open", dir).Run(); err != nil {
		return fmt.Errorf("폴더 열기: %w", err)
	}
	return nil
}

// xmlText 는 plist 에 넣을 글의 &, <, > 를 바꾼다 (폴더 이름에 들어 있을 수 있다).
func xmlText(s string) string {
	var b strings.Builder
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		return s
	}
	return b.String()
}
