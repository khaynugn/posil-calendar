package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
)

const (
	reminderHour   = 9  // 기한 알림을 띄우는 시각
	autoBackupHour = 18 // 자동 백업을 하는 시각

	reminderTitles     = 3  // 알림에 제목을 몇 건까지 적을지
	reminderTitleRunes = 40 // 제목 하나를 몇 글자까지 적을지 (Windows 알림은 긴 글을 받지 않는다)

	// 오늘 이미 했는지를 적어 두는 자리. 프로그램을 껐다 켜도 같은 날 두 번 하지 않는다.
	// (설정 표에 두지만 사용자 설정은 아니다.)
	keyRemindedOn       = "state.reminded_on"        // 기한 알림을 마지막으로 띄운 날짜
	keyBackupSlotDone   = "state.backup_slot_done"   // 마지막으로 끝낸 자동 백업 차례의 날짜
	keyBackupFailedSlot = "state.backup_failed_slot" // 자동 백업 실패를 마지막으로 알린 차례의 날짜
)

// Maintenance 는 프로그램이 떠 있는 동안 때가 되면 하는 일을 맡는다: 기한 알림, 자동 백업.
// 화면이 부르는 API 가 아니다. main 이 1분마다 Tick 을 부른다.
type Maintenance struct {
	store    *store.Store
	tasks    *TaskService
	backup   *BackupService
	settings *SettingsService
	system   System
	now      func() time.Time
}

func NewMaintenance(st *store.Store, tasks *TaskService, backup *BackupService, settings *SettingsService, system System) *Maintenance {
	return &Maintenance{store: st, tasks: tasks, backup: backup, settings: settings, system: system, now: time.Now}
}

// Tick 은 지금 할 때가 된 일을 한다. 여러 번 불러도 같은 일을 두 번 하지 않는다.
// 한 가지가 실패해도 나머지는 계속한다 (실패는 기록으로 남긴다).
func (m *Maintenance) Tick(ctx context.Context) {
	now := m.now()
	today := now.Format(domain.DateLayout)

	settings, err := m.settings.Get(ctx)
	if err != nil {
		slog.Error("설정을 읽지 못해 알림 · 자동 백업을 건너뜁니다", "error", err)
		return
	}
	if settings.DueReminder && now.Hour() >= reminderHour && m.oncePer(ctx, keyRemindedOn, today) {
		if err := m.remind(ctx, today, settings.IsOffDay); err != nil {
			slog.Error("기한 알림을 띄우지 못했습니다", "error", err)
		}
	}
	// 18:00 에 꺼져 있었다면, 다음에 켰을 때 지나간 차례(어제 18:00)를 여기서 채운다.
	if settings.AutoBackup {
		m.runAutoBackup(ctx, latestBackupSlot(now).Format(domain.DateLayout))
	}
}

// oncePer 는 key 자리에 적힌 값이 mark 보다 앞이면 mark 를 적고 true 를 돌려준다. 같은 mark 로 다시 물으면 false 다.
// 적지 못하면(저장 오류) 일을 하지 않는다: 1분마다 같은 알림이 되풀이되는 것보다 한 번 거르는 편이 낫다.
func (m *Maintenance) oncePer(ctx context.Context, key, mark string) bool {
	done, err := m.store.GetSetting(ctx, key, "")
	if err != nil || done >= mark {
		return false
	}
	if err := m.store.SetSetting(ctx, key, mark); err != nil {
		slog.Error("할 일 표시를 저장하지 못했습니다", "key", key, "error", err)
		return false
	}
	return true
}

// remind 는 오늘이 기한인 업무와 기한이 지난 업무를 Windows 알림으로 알린다. 해당하는 업무가 없으면 띄우지 않는다.
func (m *Maintenance) remind(ctx context.Context, today string, isOff func(string) bool) error {
	tasks, err := m.tasks.List(ctx)
	if err != nil {
		return err
	}
	title, body := dueSummary(tasks, today, isOff)
	if title == "" {
		return nil
	}
	return m.system.Notify(title, body)
}

// dueSummary 는 기한 알림의 제목과 본문을 만든다. 알릴 것이 없으면 둘 다 빈 글자다.
// 반복 업무는 원본 대신 오늘까지의 반복 날짜(예외 건이 없는 날짜)를 하나씩 센다. 끝내지 않은 지난 날짜는 모두 기한 지남이다.
func dueSummary(tasks []domain.Task, today string, isOff func(string) bool) (title, body string) {
	var dueToday, overdue []string
	add := func(t domain.Task, due string) {
		switch {
		case due == today:
			dueToday = append(dueToday, shorten(t.Title, reminderTitleRunes))
		case due < today:
			overdue = append(overdue, shorten(t.Title, reminderTitleRunes))
		}
	}
	taken := domain.TakenDates(tasks)
	for _, t := range tasks {
		if t.Status == domain.StatusDone || t.Kind == domain.KindEvent || t.Due == "" {
			continue
		}
		if !t.IsSeries() {
			add(t, t.Due)
			continue
		}
		for _, start := range t.OccurrenceStarts(t.Start, today, taken[t.ID], isOff) {
			add(t, t.OccurrenceDue(start))
		}
	}
	var parts []string
	if len(dueToday) > 0 {
		parts = append(parts, fmt.Sprintf("오늘 기한 %d건", len(dueToday)))
	}
	if len(overdue) > 0 {
		parts = append(parts, fmt.Sprintf("기한 지남 %d건", len(overdue)))
	}
	if len(parts) == 0 {
		return "", ""
	}
	titles := append(dueToday, overdue...)
	if len(titles) > reminderTitles {
		titles = append(titles[:reminderTitles], fmt.Sprintf("외 %d건", len(titles)-reminderTitles))
	}
	return strings.Join(parts, " · "), strings.Join(titles, "\n")
}

// runAutoBackup 은 이번 차례(slot)의 자동 백업을 아직 끝내지 않았으면 만든다.
// 마지막 백업 뒤로 바뀐 것이 없으면 만들지 않고 끝낸 것으로 친다.
// 실패하면 끝낸 것으로 치지 않으므로 다음 Tick(1분 뒤)에 다시 해 본다. 절전에서 깨어난 직후 NAS 가 아직 안 붙은 경우가 그렇다.
// 실패 알림과 기록은 차례마다 한 번만 남긴다.
func (m *Maintenance) runAutoBackup(ctx context.Context, slot string) {
	done, err := m.store.GetSetting(ctx, keyBackupSlotDone, "")
	if err != nil || done >= slot {
		return
	}
	if _, err = m.backup.autoBackup(ctx); err == nil {
		err = m.store.SetSetting(ctx, keyBackupSlotDone, slot)
	}
	if err != nil && m.oncePer(ctx, keyBackupFailedSlot, slot) {
		slog.Error("자동 백업 실패. 될 때까지 1분마다 다시 해 봅니다", "error", err)
		// 백업이 안 되는 것은 사용자가 알아야 한다 (NAS 가 끊겼거나 폴더가 사라진 경우).
		if notifyErr := m.system.Notify("자동 백업을 하지 못했습니다", err.Error()); notifyErr != nil {
			slog.Error("자동 백업 실패를 알리지 못했습니다", "error", notifyErr)
		}
	}
}

// latestBackupSlot 은 now 기준으로 가장 최근에 지난 자동 백업 시각이다 (오늘 18:00 이 지났으면 오늘, 아니면 어제 18:00).
func latestBackupSlot(now time.Time) time.Time {
	slot := time.Date(now.Year(), now.Month(), now.Day(), autoBackupHour, 0, 0, 0, now.Location())
	if now.Before(slot) {
		slot = slot.AddDate(0, 0, -1)
	}
	return slot
}

// shorten 은 글이 limit 글자를 넘으면 잘라서 끝에 말줄임표를 붙인다.
func shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
