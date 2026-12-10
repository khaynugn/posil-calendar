// Package service 는 화면이 부르는 API 다. 값 검증(domain) → 저장(store) → 변경 알림 순서로 일한다.
package service

import "time"

// 화면과 약속한 이벤트 이름. 화면 쪽 frontend/src/lib/api/events.ts 와 같은 값이어야 한다.
const (
	EventTasksChanged    = "tasks:changed"    // 업무가 바뀜
	EventChipsChanged    = "chips:changed"    // 칩이 바뀜
	EventSettingsChanged = "settings:changed" // 설정이 바뀜
	EventBackupChanged   = "backup:changed"   // 백업이 새로 생겼거나 백업 폴더가 바뀜
)

// Notifier 는 데이터가 바뀌었다고 모든 창에 알리는 통로다.
// 창이 여러 개라 서로 직접 말하지 않고, 각 창이 이 알림을 받아 목록을 다시 읽는다.
type Notifier interface {
	Emit(event string)
}

// Notice 는 운영체제 알림 하나다.
type Notice struct {
	Title, Body string
	// 누르면 열 업무와 그 건의 시작일(반복 원본이면 반복 날짜). TaskID 가 0 이면 누를 때 오늘 달력을 연다.
	TaskID int64
	Date   string
}

// System 은 운영체제에 부탁하는 일이다 (internal/shell 이 구현한다).
// 서비스는 창 · 대화상자 · 레지스트리를 직접 다루지 않고 이 통로로만 부탁한다. 그래서 서비스를 창 없이 테스트할 수 있다.
type System interface {
	// SetHotkey 는 빠른 입력 전역 단축키를 바꾼다. 새 단축키를 잡지 못하면 옛 단축키를 그대로 두고 오류를 돌려준다.
	SetHotkey(old, new string) error
	// SetAutoStart 는 컴퓨터를 켜거나 로그인할 때 함께 실행할지를 등록하거나 지운다.
	SetAutoStart(on bool) error
	// SetCloseToTray 는 창을 닫을 때 트레이로 숨길지(true) 프로그램을 끝낼지(false)를 정한다.
	SetCloseToTray(on bool)

	// 아래 셋은 사용자가 취소하면 ok 가 false 다.
	PickFolder(title, startDir string) (dir string, ok bool, err error)
	PickOpenFile(title, startDir string, filter FileFilter) (file string, ok bool, err error)
	PickSaveFile(title, name string, filter FileFilter) (file string, ok bool, err error)
	// Confirm 은 되돌리기 어려운 일을 하기 전에 묻는다. 사용자가 okLabel 버튼을 누르면 true 다.
	Confirm(title, message, okLabel string) bool

	// OpenFolder 는 탐색기로 폴더를 연다.
	OpenFolder(dir string) error
	// Notify 는 운영체제 알림을 띄운다.
	Notify(n Notice) error
	// IdleTime 은 마지막 키보드 · 마우스 입력 뒤로 지난 시간이다. 알 수 없으면 0 이다 (자리에 있다고 본다).
	IdleTime() time.Duration
}

// FileFilter 는 파일 대화상자에 보여 줄 파일 종류다 (예: {"백업 파일", "*.db"}).
type FileFilter struct {
	Name    string
	Pattern string
}
