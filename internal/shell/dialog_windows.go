package shell

import (
	"log/slog"

	"golang.org/x/sys/windows"
)

// ShowError 는 Windows 기본 오류 창을 띄운다.
// 프로그램 창을 만들기 전(데이터 파일을 못 여는 경우 등)에도 사용자에게 이유를 알리기 위해 쓴다.
func ShowError(title, message string) {
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		slog.Error("오류 창 제목 변환 실패", "error", err)
		return
	}
	messagePtr, err := windows.UTF16PtrFromString(message)
	if err != nil {
		slog.Error("오류 창 내용 변환 실패", "error", err)
		return
	}
	if _, err := windows.MessageBox(0, messagePtr, titlePtr, windows.MB_OK|windows.MB_ICONERROR); err != nil {
		slog.Error("오류 창 띄우기 실패", "error", err)
	}
}
