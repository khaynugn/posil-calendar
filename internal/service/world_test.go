package service

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"posil-calendar/internal/store"
)

// fakeSystem 은 Windows 대신 부탁받은 일을 적어 두기만 한다.
type fakeSystem struct {
	hotkeys     []string // SetHotkey 로 바뀐 단축키
	hotkeyErr   error
	autoStart   []bool
	closeToTray []bool
	notices     []string // Notify 로 띄운 알림 (제목 | 본문)
	targets     []string // 알림을 누르면 열 것 (업무 번호@날짜, 없으면 빈 글자)
	opened      []string

	pickFile   string // 대화상자에서 사용자가 고른 것. 비어 있으면 취소한 것으로 본다
	confirmYes bool
	idle       time.Duration // 마지막 입력 뒤로 지난 시간 (IdleTime)
}

func (f *fakeSystem) SetHotkey(old, new string) error {
	if f.hotkeyErr != nil {
		return f.hotkeyErr
	}
	f.hotkeys = append(f.hotkeys, old+" → "+new)
	return nil
}
func (f *fakeSystem) SetAutoStart(on bool) error { f.autoStart = append(f.autoStart, on); return nil }
func (f *fakeSystem) SetCloseToTray(on bool)     { f.closeToTray = append(f.closeToTray, on) }
func (f *fakeSystem) PickFolder(title, startDir string) (string, bool, error) {
	return f.pickFile, f.pickFile != "", nil
}
func (f *fakeSystem) PickOpenFile(title, startDir string, filter FileFilter) (string, bool, error) {
	return f.pickFile, f.pickFile != "", nil
}
func (f *fakeSystem) PickSaveFile(title, name string, filter FileFilter) (string, bool, error) {
	return f.pickFile, f.pickFile != "", nil
}
func (f *fakeSystem) Confirm(title, message, okLabel string) bool { return f.confirmYes }
func (f *fakeSystem) OpenFolder(dir string) error                 { f.opened = append(f.opened, dir); return nil }
func (f *fakeSystem) IdleTime() time.Duration                     { return f.idle }
func (f *fakeSystem) Notify(n Notice) error {
	f.notices = append(f.notices, n.Title+" | "+strings.ReplaceAll(n.Body, "\n", " / "))
	target := ""
	if n.TaskID != 0 {
		target = fmt.Sprintf("%d@%s", n.TaskID, n.Date)
	}
	f.targets = append(f.targets, target)
	return nil
}

// world 는 테스트 하나가 쓰는 서비스 한 벌이다. clock 을 바꾸면 모든 서비스의 "지금"이 바뀐다.
type world struct {
	tasks    *TaskService
	settings *SettingsService
	backup   *BackupService
	export   *ExportService
	keeper   *Maintenance
	system   *fakeSystem
	events   *recorder
	store    *store.Store
	dir      string
	clock    time.Time
}

func newWorld(t *testing.T, clock time.Time) *world {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "data", "work.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	w := &world{system: &fakeSystem{}, events: &recorder{}, store: st, dir: dir, clock: clock}
	now := func() time.Time { return w.clock }
	w.tasks = NewTaskService(st, w.events)
	w.tasks.now = now
	w.settings = NewSettingsService(st, w.events, w.system)
	w.backup = NewBackupService(st, w.settings, w.events, w.system, filepath.Join(dir, "backup"))
	w.backup.now = now
	w.export = NewExportService(st, w.system)
	w.export.now = now
	w.keeper = NewMaintenance(st, w.tasks, w.backup, w.settings, w.system)
	w.keeper.now = now
	return w
}

func (w *world) backups(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(w.dir, "backup", "*.db"))
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range files {
		files[i] = filepath.Base(f)
	}
	return files
}

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, time.Local)
}
