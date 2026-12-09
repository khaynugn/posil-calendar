package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
)

const (
	// 백업 파일 이름의 앞머리. 누가 만들었는지에 따라 다르게 붙여서, 자동 정리가 사용자가 만든 백업을 지우지 않게 한다.
	manualPrefix        = "work_"           // 「새 파일로 저장」으로 만든 것. 지우지 않는다
	autoPrefix          = "auto_"           // 매일 자동 백업. 최근 autoBackupsKept 개만 남긴다
	beforeRestorePrefix = "before_restore_" // 복원 직전의 데이터. 지우지 않는다
	backupExt           = ".db"

	autoBackupsKept = 14

	// 같은 초에 백업을 몇 번까지 만들 수 있는지 (이름 뒤에 _2, _3 ... 을 붙인다)
	sameSecondBackups = 20

	// 마지막으로 백업한 데이터의 지문. 지금 데이터의 지문과 같으면 자동 백업을 건너뛴다.
	// (설정 표에 두지만 사용자 설정은 아니다. 복원해도 바뀌지 않는다.)
	keyBackedUpFingerprint = "state.backed_up_fingerprint"
)

// BackupInfo 는 「설정」 화면과 왼쪽 메뉴의 설정 버튼에 보여 줄 백업 상태다.
type BackupInfo struct {
	// 백업 폴더의 전체 경로
	Dir string `json:"dir"`
	// 가장 최근 백업을 만든 시각 (RFC3339). 백업이 하나도 없으면 빈 글자
	LastAt string `json:"lastAt"`
}

// BackupService 는 백업 · 복원을 다루는 API 다.
type BackupService struct {
	store      *store.Store
	settings   *SettingsService
	notify     Notifier
	system     System
	now        func() time.Time
	defaultDir string
}

// NewBackupService 를 만든다. defaultDir 은 사용자가 백업 폴더를 따로 고르지 않았을 때 쓰는 폴더다.
func NewBackupService(st *store.Store, settings *SettingsService, notify Notifier, system System, defaultDir string) *BackupService {
	return &BackupService{store: st, settings: settings, notify: notify, system: system, now: time.Now, defaultDir: defaultDir}
}

// Info 는 백업 폴더와 마지막 백업 시각을 돌려준다.
func (b *BackupService) Info(ctx context.Context) (BackupInfo, error) {
	dir, err := b.dir(ctx)
	if err != nil {
		return BackupInfo{}, err
	}
	info := BackupInfo{Dir: dir}
	if last := newestBackup(dir, ""); !last.IsZero() {
		info.LastAt = last.Format(time.RFC3339)
	}
	return info, nil
}

// BackupNow 는 지금 데이터를 백업 폴더에 새 파일로 저장하고 그 파일 이름을 돌려준다.
func (b *BackupService) BackupNow(ctx context.Context) (string, error) {
	dir, err := b.dir(ctx)
	if err != nil {
		return "", err
	}
	return b.backupAs(ctx, dir, manualPrefix, "")
}

// OpenFolder 는 백업 폴더를 탐색기로 연다. 아직 없으면 만든다.
func (b *BackupService) OpenFolder(ctx context.Context) error {
	dir, err := b.dir(ctx)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("백업 폴더 만들기: %w", err)
	}
	return b.system.OpenFolder(dir)
}

// ChooseFolder 는 백업 폴더를 고르게 한다 (OneDrive · NAS 폴더로 바꾸면 다른 PC 와 나눠 쓸 수 있다).
// 사용자가 취소하면 false 를 돌려준다. 이미 있는 백업 파일은 옮기지 않는다.
func (b *BackupService) ChooseFolder(ctx context.Context) (bool, error) {
	current, err := b.dir(ctx)
	if err != nil {
		return false, err
	}
	dir, ok, err := b.system.PickFolder("백업 폴더 고르기", current)
	if err != nil || !ok {
		return false, err
	}
	err = b.settings.change(ctx, func(s domain.Settings) domain.Settings {
		s.BackupDir = dir
		return s
	})
	if err != nil {
		return false, err
	}
	// 새 폴더에는 아직 백업이 없으므로, 데이터가 그대로여도 다음 자동 백업 때 하나 만들게 한다.
	if err := b.store.SetSetting(ctx, keyBackedUpFingerprint, ""); err != nil {
		return false, err
	}
	b.notify.Emit(EventBackupChanged)
	return true, nil
}

// Restore 는 사용자가 고른 백업 파일의 내용으로 지금 데이터를 바꾼다. 취소하면 false 를 돌려준다.
// 바꾸기 전에 지금 데이터를 백업 폴더에 따로 저장한다. 그 저장이 실패하면 복원하지 않는다.
func (b *BackupService) Restore(ctx context.Context) (bool, error) {
	dir, err := b.dir(ctx)
	if err != nil {
		return false, err
	}
	file, ok, err := b.system.PickOpenFile("복원할 백업 파일 고르기", dir, FileFilter{Name: "백업 파일", Pattern: "*" + backupExt})
	if err != nil || !ok {
		return false, err
	}
	message := fmt.Sprintf("지금 데이터를 「%s」의 내용으로 바꿉니다.\n바꾸기 전 데이터는 백업 폴더에 따로 저장해 둡니다.", filepath.Base(file))
	if !b.system.Confirm("복원", message, "복원") {
		return false, nil
	}
	if _, err := b.backupAs(ctx, dir, beforeRestorePrefix, ""); err != nil {
		return false, fmt.Errorf("복원 전 데이터를 저장하지 못해 복원하지 않았습니다: %w", err)
	}
	if err := b.store.RestoreFrom(ctx, file); err != nil {
		return false, err
	}
	b.notify.Emit(EventTasksChanged)
	b.notify.Emit(EventChipsChanged)
	return true, nil
}

// autoBackup 은 마지막 백업 뒤로 데이터가 바뀌었을 때만 자동 백업을 만들고, 오래된 자동 백업을 정리한다.
// 만들었으면 true 를 돌려준다.
func (b *BackupService) autoBackup(ctx context.Context) (bool, error) {
	dir, err := b.dir(ctx)
	if err != nil {
		return false, err
	}
	// 같은 내용의 백업이 쌓여 정작 필요한 옛 백업을 밀어내지 않게 한다.
	current, err := b.fingerprint(ctx)
	if err != nil {
		return false, err
	}
	backedUp, err := b.store.GetSetting(ctx, keyBackedUpFingerprint, "")
	if err != nil {
		return false, err
	}
	if current == backedUp {
		return false, nil
	}
	if _, err := b.backupAs(ctx, dir, autoPrefix, current); err != nil {
		return false, err
	}
	return true, pruneAutoBackups(dir)
}

// backupAs 는 dir 에 "<앞머리><YYMMDD_HHmm>.db" 로 백업을 만든다.
// 같은 분에 또 만들면 초까지 붙이고, 같은 초에 또 만들면 뒤에 번호를 붙인다.
// fingerprint 는 지금 데이터의 지문이다. 이미 계산했으면 넘기고, 비어 있으면 여기서 계산한다.
func (b *BackupService) backupAs(ctx context.Context, dir, prefix, fingerprint string) (string, error) {
	now := b.now()
	taken := func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	}
	name := prefix + now.Format("060102_1504") + backupExt
	if taken(name) {
		name = prefix + now.Format("060102_150405") + backupExt
	}
	for n := 2; taken(name) && n <= sameSecondBackups; n++ {
		name = fmt.Sprintf("%s%s_%d%s", prefix, now.Format("060102_150405"), n, backupExt)
	}
	if fingerprint == "" {
		var err error
		if fingerprint, err = b.fingerprint(ctx); err != nil {
			return "", err
		}
	}
	if err := b.store.BackupTo(ctx, filepath.Join(dir, name)); err != nil {
		return "", err
	}
	// 지문을 적지 못해도 백업 파일은 만들어졌다. 다음 자동 백업이 한 번 더 만들어질 뿐이라 여기서는 넘어간다.
	_ = b.store.SetSetting(ctx, keyBackedUpFingerprint, fingerprint)
	b.notify.Emit(EventBackupChanged)
	return name, nil
}

// fingerprint 는 지금 업무 데이터(업무 · 칩과 딸린 것 전부)의 지문이다. 내용이 같으면 값도 같다.
func (b *BackupService) fingerprint(ctx context.Context) (string, error) {
	tasks, err := b.store.ListTasks(ctx)
	if err != nil {
		return "", err
	}
	chips, err := b.store.ListChips(ctx)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(struct {
		Tasks []domain.Task
		Chips []domain.Chip
	}{tasks, chips})
	if err != nil {
		return "", fmt.Errorf("데이터 지문 만들기: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// dir 은 지금 쓰는 백업 폴더다.
func (b *BackupService) dir(ctx context.Context) (string, error) {
	settings, err := b.settings.Get(ctx)
	if err != nil {
		return "", err
	}
	if settings.BackupDir != "" {
		return settings.BackupDir, nil
	}
	return b.defaultDir, nil
}

// newestBackup 은 dir 에서 이름이 prefix 로 시작하는 백업 중 가장 최근 것을 만든 시각이다. 없으면 빈 시각이다.
func newestBackup(dir, prefix string) time.Time {
	var newest time.Time
	for _, name := range backupNames(dir, prefix) {
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	return newest
}

// backupNames 는 dir 바로 아래에서 이름이 prefix 로 시작하는 백업 파일의 이름들이다. 폴더가 없으면 비어 있다.
// 폴더 이름에 [ ] 같은 글자가 있어도 되도록, 패턴 찾기(Glob) 대신 목록을 읽어 이름을 직접 비교한다.
func backupNames(dir, prefix string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasPrefix(name, prefix) && strings.HasSuffix(name, backupExt) {
			names = append(names, name)
		}
	}
	return names
}

// 이 프로그램이 만든 자동 백업의 이름 모양: auto_YYMMDD_HHmm(ss)(_번호).db
var autoBackupName = regexp.MustCompile(`^auto_\d{6}_\d{4}(\d{2})?(_\d+)?\.db$`)

// pruneAutoBackups 는 자동 백업을 최근 autoBackupsKept 개만 남기고 지운다.
// 이름에 만든 시각이 들어 있어서 이름순이 곧 시간순이다.
// 이름 모양이 정확히 맞는 것만 지운다. 사용자가 auto_ 로 시작하는 다른 파일을 넣어 두었어도 건드리지 않는다.
func pruneAutoBackups(dir string) error {
	var names []string
	for _, name := range backupNames(dir, autoPrefix) {
		if autoBackupName.MatchString(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var failed []string
	for i := 0; i < len(names)-autoBackupsKept; i++ {
		if err := os.Remove(filepath.Join(dir, names[i])); err != nil {
			failed = append(failed, names[i])
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("오래된 자동 백업을 지우지 못했습니다: %s", strings.Join(failed, ", "))
	}
	return nil
}
