package shell

// WindowService 는 화면이 창을 다룰 때 부르는 API 다.
type WindowService struct {
	shell *Shell
}

// Service 는 화면에 노출할 창 API 를 돌려준다.
func (s *Shell) Service() *WindowService { return &WindowService{shell: s} }

// HideQuick 은 빠른 입력 창을 숨긴다 (추가를 마쳤거나 Esc 를 눌렀을 때).
func (w *WindowService) HideQuick() { w.shell.HideQuick() }

// FitQuick 은 빠른 입력 창 높이를 카드 높이(px)에 맞춘다.
func (w *WindowService) FitQuick(height int) { w.shell.FitQuick(height) }

// ShowQuick 은 빠른 입력 창을 띄운다 (본 창에 입력 칸이 없는 화면에서 단축키를 눌렀을 때).
func (w *WindowService) ShowQuick() { w.shell.ShowQuick() }

// ShowMain 은 본 창을 앞으로 가져온다.
func (w *WindowService) ShowMain() { w.shell.ShowMain() }
