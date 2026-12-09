// Package appdir 는 데이터를 두는 위치를 정한다.
// Windows 는 실행 파일 옆 폴더에 두어, 폴더째 복사하면 다른 PC 에서도 그대로 쓸 수 있게 한다.
// Mac 은 앱(.app) 안에 파일을 쓸 수 없어서 사용자 폴더의 Application Support 에 둔다 (base 는 운영체제별 파일에).
package appdir

import (
	"fmt"
	"os"
	"path/filepath"
)

// 로그 파일이 이 크기를 넘으면 시작할 때 비운다. 문제를 추적하는 데는 최근 기록이면 충분하다.
const maxLogBytes = 1 << 20

// DataFile 은 실행 파일 옆 data 폴더 안의 파일 경로를 돌려준다.
func DataFile(name string) (string, error) {
	return Dir(filepath.Join("data", name))
}

// Dir 은 데이터 자리 안의 폴더(또는 파일) 경로를 돌려준다. 예: Dir("backup")
func Dir(name string) (string, error) {
	root, err := base()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, name), nil
}

// OpenLog 는 data 폴더의 로그 파일을 이어 쓰기로 연다.
// 창만 있는 프로그램이라 콘솔이 없으므로, 오류를 남길 곳은 이 파일뿐이다.
func OpenLog(name string) (*os.File, error) {
	file, err := DataFile(name)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, fmt.Errorf("데이터 폴더 만들기: %w", err)
	}
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, err := os.Stat(file); err == nil && info.Size() > maxLogBytes {
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	f, err := os.OpenFile(file, flags, 0o644)
	if err != nil {
		return nil, fmt.Errorf("로그 파일 열기: %w", err)
	}
	return f, nil
}
