package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"work-planner/internal/domain"
)

func TestAutoBackup(t *testing.T) {
	w := newWorld(t, at(1, 17, 59))
	ctx := context.Background()
	settings, _ := w.settings.Get(ctx)
	settings.DueReminder = false
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}
	if _, err := w.tasks.Create(ctx, domain.TaskInput{Title: "견적 비교"}); err != nil {
		t.Fatal(err)
	}

	// 처음 켰을 때: 어제 18:00 차례의 백업이 없으므로 바로 하나 만든다.
	w.keeper.Tick(ctx)
	if got := w.backups(t); len(got) != 1 || got[0] != "auto_261201_1759.db" {
		t.Fatalf("처음 백업 = %v", got)
	}
	// 18:00 이 됐지만 그 뒤로 바뀐 것이 없으면 만들지 않는다.
	w.clock = at(1, 18, 0)
	w.keeper.Tick(ctx)
	if got := w.backups(t); len(got) != 1 {
		t.Fatalf("바뀐 것이 없는데 백업했다: %v", got)
	}

	// 다음 날: 데이터를 바꾸고 18:00 이 지나면 하나 만든다. 같은 차례에 두 번 만들지 않는다.
	w.clock = at(2, 10, 0)
	touch(t, w)
	w.keeper.Tick(ctx)
	if got := w.backups(t); len(got) != 1 {
		t.Fatalf("18:00 전에 백업했다: %v", got)
	}
	w.clock = at(2, 18, 0)
	w.keeper.Tick(ctx)
	touch(t, w)
	w.clock = at(2, 18, 1)
	w.keeper.Tick(ctx)
	if got := w.backups(t); len(got) != 2 || got[1] != "auto_261202_1800.db" {
		t.Fatalf("둘째 날 백업 = %v", got)
	}
	// 프로그램을 껐다 켜도(기억이 없는 새 Maintenance) 같은 차례에 또 만들지 않는다.
	restarted := NewMaintenance(w.store, w.tasks, w.backup, w.settings, w.system)
	restarted.now = func() time.Time { return w.clock }
	restarted.Tick(ctx)
	if got := w.backups(t); len(got) != 2 {
		t.Fatalf("다시 켠 뒤 같은 차례에 또 백업했다: %v", got)
	}

	// 직접 만든 백업은 이름이 다르고, 같은 분에 또 만들면 초까지 붙는다.
	first, err := w.backup.BackupNow(ctx)
	if err != nil || first != "work_261202_1801.db" {
		t.Fatalf("직접 백업 = %q, %v", first, err)
	}
	if second, err := w.backup.BackupNow(ctx); err != nil || second != "work_261202_180100.db" {
		t.Fatalf("같은 분의 두 번째 백업 = %q, %v", second, err)
	}
	info, err := w.backup.Info(ctx)
	if err != nil || info.Dir != filepath.Join(w.dir, "backup") || info.LastAt == "" {
		t.Fatalf("백업 정보 = %+v, %v", info, err)
	}

	// 자동 백업은 14개만 남기고, 직접 만든 백업은 지우지 않는다.
	for day := 3; day <= 20; day++ {
		w.clock = at(day, 18, 0)
		touch(t, w)
		w.keeper.Tick(ctx)
	}
	var auto, manual int
	for _, name := range w.backups(t) {
		switch {
		case strings.HasPrefix(name, autoPrefix):
			auto++
		case strings.HasPrefix(name, manualPrefix):
			manual++
		}
	}
	if auto != autoBackupsKept || manual != 2 {
		t.Fatalf("자동 %d개, 직접 %d개: %v", auto, manual, w.backups(t))
	}
	if got := w.backups(t)[0]; got != "auto_261207_1800.db" {
		t.Fatalf("가장 오래 남은 자동 백업 = %s", got)
	}

	// 자동 백업을 끄면 만들지 않는다.
	settings, _ = w.settings.Get(ctx)
	settings.AutoBackup = false
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}
	before := len(w.backups(t))
	w.clock = at(21, 18, 0)
	touch(t, w)
	w.keeper.Tick(ctx)
	if got := len(w.backups(t)); got != before {
		t.Fatalf("끈 뒤에 백업했다: %d → %d", before, got)
	}
}

// touch 는 데이터를 "백업 뒤에 바뀐 것"으로 만든다.
func touch(t *testing.T, w *world) {
	t.Helper()
	if _, err := w.tasks.Create(context.Background(), domain.TaskInput{Title: "바뀐 내용"}); err != nil {
		t.Fatal(err)
	}
}

func TestRestoreAndExport(t *testing.T) {
	w := newWorld(t, at(1, 10, 0))
	ctx := context.Background()
	if _, err := w.tasks.Create(ctx, domain.TaskInput{Title: "백업에 들어갈 업무", Due: "2026-12-04"}); err != nil {
		t.Fatal(err)
	}
	name, err := w.backup.BackupNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.tasks.Create(ctx, domain.TaskInput{Title: "백업 뒤에 만든 업무"}); err != nil {
		t.Fatal(err)
	}

	// 파일을 고르지 않았거나 확인에서 그만두면 아무것도 바뀌지 않는다.
	if ok, err := w.backup.Restore(ctx); ok || err != nil {
		t.Fatalf("취소 = %v, %v", ok, err)
	}
	w.system.pickFile = filepath.Join(w.dir, "backup", name)
	if ok, err := w.backup.Restore(ctx); ok || err != nil {
		t.Fatalf("확인에서 그만둠 = %v, %v", ok, err)
	}
	if list, _ := w.tasks.List(ctx); len(list) != 2 {
		t.Fatalf("취소했는데 바뀌었다: %d건", len(list))
	}

	w.system.confirmYes = true
	w.clock = at(1, 10, 5)
	w.events.events = nil
	if ok, err := w.backup.Restore(ctx); !ok || err != nil {
		t.Fatalf("복원 = %v, %v", ok, err)
	}
	if list, _ := w.tasks.List(ctx); len(list) != 1 || list[0].Title != "백업에 들어갈 업무" {
		t.Fatalf("복원한 목록 = %+v", list)
	}
	// 복원 전의 데이터가 따로 남아 있어야 하고, 창들이 목록을 다시 읽게 알려야 한다.
	saved := w.backups(t)
	if len(saved) != 2 || !strings.HasPrefix(saved[0], beforeRestorePrefix) {
		t.Fatalf("복원 전 백업 = %v", saved)
	}
	if got := strings.Join(w.events.events, ","); got != EventBackupChanged+","+EventTasksChanged+","+EventChipsChanged {
		t.Fatalf("알림 = %s", got)
	}

	// 내보내기
	w.system.pickFile = filepath.Join(w.dir, "out.csv")
	if ok, err := w.export.ExportTasks(ctx, "csv"); !ok || err != nil {
		t.Fatalf("CSV = %v, %v", ok, err)
	}
	csv, _ := os.ReadFile(w.system.pickFile)
	if !strings.HasPrefix(string(csv), "\uFEFF종류,제목,") || !strings.Contains(string(csv), "업무,백업에 들어갈 업무,2026-12-04,2026-12-04,,대기,보통,") {
		t.Fatalf("CSV 내용 = %q", csv)
	}
	w.system.pickFile = filepath.Join(w.dir, "out.json")
	if ok, err := w.export.ExportTasks(ctx, "json"); !ok || err != nil {
		t.Fatalf("JSON = %v, %v", ok, err)
	}
	if json, _ := os.ReadFile(w.system.pickFile); !strings.Contains(string(json), `"title": "백업에 들어갈 업무"`) {
		t.Fatalf("JSON 내용 = %s", json)
	}
	if _, err := w.export.ExportTasks(ctx, "xml"); err == nil {
		t.Fatal("알 수 없는 형식은 거절해야 한다")
	}
	w.system.pickFile = filepath.Join(w.dir, "report.txt")
	if ok, err := w.export.SaveText(ctx, "업무보고_261201.txt", "오늘 한 일\n- 견적 비교"); !ok || err != nil {
		t.Fatalf("글 저장 = %v, %v", ok, err)
	}
	if text, _ := os.ReadFile(w.system.pickFile); string(text) != "오늘 한 일\r\n- 견적 비교" {
		t.Fatalf("저장된 글 = %q", text)
	}
}

func TestBackupFolderWithSpecialName(t *testing.T) {
	w := newWorld(t, at(1, 18, 0))
	ctx := context.Background()
	settings, _ := w.settings.Get(ctx)
	settings.DueReminder = false
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}

	// 폴더 이름의 [ ] 는 파일 찾기 패턴의 글자 묶음으로 읽힐 수 있는 글자다. 옆에는 그 패턴에 걸리는 폴더를 둔다.
	chosen := filepath.Join(w.dir, "backup[1]")
	neighbour := filepath.Join(w.dir, "backup1")
	if err := os.MkdirAll(neighbour, 0o755); err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= 20; day++ {
		name := filepath.Join(neighbour, fmt.Sprintf("auto_2611%02d_1800.db", day))
		if err := os.WriteFile(name, []byte("옆 폴더의 파일"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// 고르기를 취소하면 그대로다.
	if ok, err := w.backup.ChooseFolder(ctx); ok || err != nil {
		t.Fatalf("취소 = %v, %v", ok, err)
	}
	w.system.pickFile = chosen
	if ok, err := w.backup.ChooseFolder(ctx); !ok || err != nil {
		t.Fatalf("폴더 바꾸기 = %v, %v", ok, err)
	}
	if info, _ := w.backup.Info(ctx); info.Dir != chosen || info.LastAt != "" {
		t.Fatalf("바꾼 직후 = %+v", info)
	}

	// 사용자가 넣어 둔, auto_ 로 시작하지만 이 프로그램이 만든 이름이 아닌 파일은 정리 대상이 아니다.
	if err := os.MkdirAll(chosen, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(chosen, "auto_내가 둔 파일.db"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= 20; day++ {
		w.clock = at(day, 18, 0)
		touch(t, w)
		w.keeper.Tick(ctx)
	}
	names := backupNames(chosen, autoPrefix)
	if len(names) != autoBackupsKept+1 {
		t.Fatalf("자동 백업 %d개: %v", len(names), names)
	}
	if info, _ := w.backup.Info(ctx); info.LastAt == "" {
		t.Fatal("마지막 백업 시각을 찾지 못했다")
	}
	if left := backupNames(neighbour, autoPrefix); len(left) != 20 {
		t.Fatalf("옆 폴더의 파일을 지웠다: %d개 남음", len(left))
	}
}

func TestAutoBackupRetriesAfterFailure(t *testing.T) {
	w := newWorld(t, at(1, 18, 0))
	ctx := context.Background()
	setDir := func(dir string) {
		t.Helper()
		err := w.settings.change(ctx, func(s domain.Settings) domain.Settings {
			s.BackupDir, s.DueReminder = dir, false
			return s
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	touch(t, w)

	// 백업 폴더를 만들 수 없는 경로로 둔다 (파일 아래에는 폴더를 만들 수 없다). 끊긴 NAS 를 흉내 낸다.
	blocker := filepath.Join(w.dir, "막힌 길")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	setDir(filepath.Join(blocker, "backup"))
	w.keeper.Tick(ctx)
	w.clock = at(1, 18, 1)
	w.keeper.Tick(ctx)
	if len(w.system.notices) != 1 || !strings.HasPrefix(w.system.notices[0], "자동 백업을 하지 못했습니다") {
		t.Fatalf("실패 알림은 차례마다 한 번이다: %v", w.system.notices)
	}

	// 길이 뚫리면 다음 날까지 기다리지 않고 곧바로 백업한다.
	good := filepath.Join(w.dir, "backup")
	setDir(good)
	w.clock = at(1, 18, 2)
	w.keeper.Tick(ctx)
	if names := backupNames(good, autoPrefix); len(names) != 1 || names[0] != "auto_261201_1802.db" {
		t.Fatalf("다시 해 본 백업 = %v", names)
	}
	w.keeper.Tick(ctx)
	if names := backupNames(good, autoPrefix); len(names) != 1 {
		t.Fatalf("끝낸 차례를 또 했다: %v", names)
	}
}

func TestBackupNamesAndLeftovers(t *testing.T) {
	w := newWorld(t, at(1, 10, 0))
	ctx := context.Background()
	dir := filepath.Join(w.dir, "backup")

	// 같은 초에 여러 번 만들어도 이름이 겹치지 않는다.
	var names []string
	for i := 0; i < 4; i++ {
		name, err := w.backup.BackupNow(ctx)
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	want := "work_261201_1000.db work_261201_100000.db work_261201_100000_2.db work_261201_100000_3.db"
	if got := strings.Join(names, " "); got != want {
		t.Fatalf("이름 = %s", got)
	}

	// 만들다 만 파일(.tmp)은 백업으로 세지 않고, 같은 이름으로 다시 만들 때 방해하지도 않는다.
	w.clock = at(1, 10, 1)
	stale := filepath.Join(dir, "work_261201_1001.db.tmp")
	if err := os.WriteFile(stale, []byte("반쯤 쓰인 파일"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := len(backupNames(dir, "")); got != 4 {
		t.Fatalf("만들다 만 파일을 백업으로 셌다: %d개", got)
	}
	if name, err := w.backup.BackupNow(ctx); err != nil || name != "work_261201_1001.db" {
		t.Fatalf("만들다 만 파일이 있을 때의 백업 = %q, %v", name, err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("만들다 만 파일이 남았다: %v", err)
	}
}
