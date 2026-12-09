package shell

import (
	"log/slog"
	"os/exec"
)

// ShowError 는 Mac 기본 경고 창을 띄운다.
// 프로그램 창을 만들기 전(데이터 파일을 못 여는 경우 등)에도 사용자에게 이유를 알리기 위해 쓴다.
// 제목 · 내용은 스크립트 글에 끼워 넣지 않고 인자로 넘겨서, 따옴표가 든 글도 그대로 보인다.
func ShowError(title, message string) {
	script := []string{
		"-e", "on run argv",
		"-e", "display alert (item 1 of argv) message (item 2 of argv) as critical",
		"-e", "end run",
		title, message,
	}
	if err := exec.Command("osascript", script...).Run(); err != nil {
		slog.Error("오류 창 띄우기 실패", "error", err)
	}
}
