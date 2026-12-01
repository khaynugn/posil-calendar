// Package service 는 화면이 부르는 API 다. 값 검증(domain) → 저장(store) → 변경 알림 순서로 일한다.
package service

// 화면과 약속한 이벤트 이름. 화면 쪽 frontend/src/lib/api/events.ts 와 같은 값이어야 한다.
const (
	EventTasksChanged = "tasks:changed" // 업무 · 일정이 바뀜
	EventChipsChanged = "chips:changed" // 칩이 바뀜
)

// Notifier 는 데이터가 바뀌었다고 모든 창에 알리는 통로다.
// 창이 여러 개라 서로 직접 말하지 않고, 각 창이 이 알림을 받아 목록을 다시 읽는다.
type Notifier interface {
	Emit(event string)
}
