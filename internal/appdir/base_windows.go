package appdir

import (
	"fmt"
	"os"
	"path/filepath"
)

// base 는 실행 파일이 있는 폴더다.
func base() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("실행 파일 위치 찾기: %w", err)
	}
	return filepath.Dir(exe), nil
}
