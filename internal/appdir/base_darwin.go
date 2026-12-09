package appdir

import (
	"fmt"
	"os"
	"path/filepath"
)

// base 는 ~/Library/Application Support/posil-calendar 다.
func base() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("데이터 폴더 위치 찾기: %w", err)
	}
	return filepath.Join(dir, "posil-calendar"), nil
}
