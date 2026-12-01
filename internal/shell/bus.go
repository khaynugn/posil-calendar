package shell

import "github.com/wailsapp/wails/v3/pkg/application"

// Bus 는 서비스가 낸 변경 알림을 모든 창에 전한다 (service.Notifier 구현).
// 서비스는 앱보다 먼저 만들어지므로, 앱이 생긴 뒤 Attach 로 연결한다.
type Bus struct {
	app *application.App
}

// Attach 는 알림을 내보낼 앱을 연결한다.
func (b *Bus) Attach(app *application.App) { b.app = app }

// Emit 은 모든 창에 이벤트를 보낸다. 앱이 연결되기 전의 알림은 받을 창이 없으므로 버린다.
func (b *Bus) Emit(event string) {
	if b.app != nil {
		b.app.Event.Emit(event)
	}
}
