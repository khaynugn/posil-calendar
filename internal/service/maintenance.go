package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"posil-calendar/internal/domain"
	"posil-calendar/internal/store"
)

const (
	summaryHour    = 5  // 아침 요약을 이 시각 이후, 사용자가 자리에 있는 첫 순간에 띄운다
	autoBackupHour = 18 // 자동 백업을 하는 시각

	// 마지막 입력이 이만큼 안이면 자리에 있다고 본다. 그날 처음 켤 때 · 잠자기에서 깬 때는 늘 그렇고,
	// 밤새 켜 둔 PC 에서는 05:00 에 아무도 없을 때가 아니라 아침에 처음 만질 때 띄운다.
	summaryActiveWithin = 2 * time.Minute

	summaryLines       = 4  // 아침 요약 본문 줄 수 (Windows 알림은 본문을 4줄까지 보여 준다)
	summaryTitleRunes  = 16 // 아침 요약 한 줄의 제목 길이. 시각 · 「오늘 마감」을 붙여도 알림 폭 한 줄에 들게 짧게 둔다
	reminderTitleRunes = 40 // 항목 알림 제목 길이 (알림은 긴 글을 받지 않는다)

	// 오늘 이미 했는지를 적어 두는 자리. 프로그램을 껐다 켜도 같은 날 두 번 하지 않는다.
	// (설정 표에 두지만 사용자 설정은 아니다.)
	keySummaryOn        = "state.reminded_on"        // 아침 요약을 마지막으로 띄운 날짜 (옛 09:00 기한 알림과 같은 자리)
	keyAlarmsCheckedAt  = "state.alarms_checked_at"  // 항목 알림을 마지막으로 살핀 시각 (RFC3339)
	keyBackupSlotDone   = "state.backup_slot_done"   // 마지막으로 끝낸 자동 백업 차례의 날짜
	keyBackupFailedSlot = "state.backup_failed_slot" // 자동 백업 실패를 마지막으로 알린 차례의 날짜
)

// Maintenance 는 프로그램이 떠 있는 동안 때가 되면 하는 일을 맡는다: 아침 요약, 항목 알림, 자동 백업.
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
	if err := m.alarms(ctx, now, settings.IsOffDay); err != nil {
		slog.Error("항목 알림을 살피지 못했습니다", "error", err)
	}
	if settings.DueReminder && now.Hour() >= summaryHour && m.pending(ctx, keySummaryOn, today) &&
		m.system.IdleTime() < summaryActiveWithin && m.oncePer(ctx, keySummaryOn, today) {
		if err := m.summary(ctx, now, settings.IsOffDay); err != nil {
			slog.Error("아침 요약을 띄우지 못했습니다", "error", err)
		}
	}
	// 18:00 에 꺼져 있었다면, 다음에 켰을 때 지나간 차례(어제 18:00)를 여기서 채운다.
	if settings.AutoBackup {
		m.runAutoBackup(ctx, latestBackupSlot(now).Format(domain.DateLayout))
	}
}

// pending 은 key 자리에 적힌 값이 mark 보다 앞인지(아직 안 했는지)다. 읽지 못하면 false 다.
func (m *Maintenance) pending(ctx context.Context, key, mark string) bool {
	done, err := m.store.GetSetting(ctx, key, "")
	return err == nil && done < mark
}

// oncePer 는 key 자리에 적힌 값이 mark 보다 앞이면 mark 를 적고 true 를 돌려준다. 같은 mark 로 다시 물으면 false 다.
// 적지 못하면(저장 오류) 일을 하지 않는다: 1분마다 같은 알림이 되풀이되는 것보다 한 번 거르는 편이 낫다.
func (m *Maintenance) oncePer(ctx context.Context, key, mark string) bool {
	if !m.pending(ctx, key, mark) {
		return false
	}
	if err := m.store.SetSetting(ctx, key, mark); err != nil {
		slog.Error("할 일 표시를 저장하지 못했습니다", "key", key, "error", err)
		return false
	}
	return true
}

// alarms 는 앞서 살핀 뒤로 알림 시각이 온 항목 알림을 띄운다.
// 살핀 시각을 먼저 적고 띄운다: 적지 못하면 띄우지 않아서, 같은 알림이 1분마다 되풀이되지 않는다.
// 처음 살피는 때는 지금부터 센다 (기능을 켜기 전의 알림을 한꺼번에 띄우지 않는다).
// 꺼져 있던 동안은 MaxRemind(30일)까지 거슬러 살피고, 그중 아직 시작 전(또는 막 시작한) 것만 띄운다 (domain.DueAlarms).
// 시계가 뒤로 갔으면(살핀 시각이 하루 안쪽으로 앞섬) 그 시각까지는 이미 살핀 구간이라 건너뛴다.
func (m *Maintenance) alarms(ctx context.Context, now time.Time, isOff func(string) bool) error {
	saved, err := m.store.GetSetting(ctx, keyAlarmsCheckedAt, "")
	if err != nil {
		return err
	}
	after := now
	if last, err := time.Parse(time.RFC3339, saved); err == nil {
		switch {
		case last.After(now) && last.Before(now.Add(24*time.Hour)):
			return nil
		case last.Before(now):
			after = last
			if oldest := now.Add(-domain.MaxRemind * time.Minute); after.Before(oldest) {
				after = oldest
			}
		}
	}
	// 목록을 먼저 읽는다: 읽지 못하면 살핀 시각을 옮기지 않아 다음 Tick 에 같은 구간을 다시 본다.
	tasks, err := m.tasks.List(ctx)
	if err != nil {
		return err
	}
	if err := m.store.SetSetting(ctx, keyAlarmsCheckedAt, now.Format(time.RFC3339)); err != nil {
		return err
	}
	if !after.Before(now) {
		return nil
	}
	for _, alarm := range domain.DueAlarms(tasks, after, now, isOff) {
		notice := Notice{Title: shorten(alarm.Task.Title, reminderTitleRunes), Body: alarmBody(alarm, now), TaskID: alarm.Task.ID, Date: alarm.Start}
		if err := m.system.Notify(notice); err != nil {
			slog.Error("항목 알림을 띄우지 못했습니다", "task", alarm.Task.ID, "error", err)
		}
	}
	return nil
}

// alarmBody 는 항목 알림의 본문이다. 예: "오늘 14:00 시작 · 30분 뒤", "내일 09:00 마감 · 1일 뒤", "오늘 10:00 시작 · 지금"
func alarmBody(a domain.Alarm, now time.Time) string {
	what := "시작"
	if a.ByDue {
		what = "마감"
	}
	when := dayWord(a.At.Format(domain.DateLayout), now.Format(domain.DateLayout)) + " " + a.At.Format("15:04") + " " + what
	return when + " · " + untilWord(a.At.Sub(now), a.Task.Remind)
}

// untilWord 는 남은 시간을 적는다. 알림 값(remind 분)대로 제때 뜬 것은 화면의 알림 이름과 같은 단위로(「36시간 뒤」 「90분 뒤」),
// 늦게 뜬 것(꺼져 있다 켬)은 「1일 2시간 뒤」 「1시간 30분 뒤」처럼 적는다. 남은 시간이 없으면 「지금」이다.
// 분은 올림한다: Tick 은 알림 시각보다 1분 안쪽으로 늦게 오므로 제때 뜬 것은 늘 remind 분이 된다.
func untilWord(left time.Duration, remind int) string {
	const day = 24 * 60
	minutes := int((left + time.Minute - 1) / time.Minute)
	if minutes > 0 && minutes == remind {
		switch {
		case remind%day == 0:
			return fmt.Sprintf("%d일 뒤", remind/day)
		case remind%60 == 0:
			return fmt.Sprintf("%d시간 뒤", remind/60)
		}
		return fmt.Sprintf("%d분 뒤", remind)
	}
	switch {
	case minutes < 1:
		return "지금"
	case minutes < 60:
		return fmt.Sprintf("%d분 뒤", minutes)
	case minutes < day && minutes%60 == 0:
		return fmt.Sprintf("%d시간 뒤", minutes/60)
	case minutes < day:
		return fmt.Sprintf("%d시간 %d분 뒤", minutes/60, minutes%60)
	case minutes%day < 60:
		return fmt.Sprintf("%d일 뒤", minutes/day)
	}
	return fmt.Sprintf("%d일 %d시간 뒤", minutes/day, minutes%day/60)
}

// dayWord 는 date 를 today 기준으로 「오늘」 「내일」 「12월 24일 (목)」처럼 적는다.
func dayWord(date, today string) string {
	switch date {
	case today:
		return "오늘"
	case domain.AddDays(today, 1):
		return "내일"
	}
	return dayLabel(date)
}

var weekdayNames = [...]string{"일", "월", "화", "수", "목", "금", "토"}

// dayLabel 은 날짜를 「12월 10일 (수)」로 적는다.
func dayLabel(date string) string {
	d, err := time.Parse(domain.DateLayout, date)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%d월 %d일 (%s)", d.Month(), d.Day(), weekdayNames[d.Weekday()])
}

// summary 는 아침 요약을 띄운다. 오늘 할 것도 기한 지난 것도 없으면 띄우지 않는다.
func (m *Maintenance) summary(ctx context.Context, now time.Time, isOff func(string) bool) error {
	tasks, err := m.tasks.List(ctx)
	if err != nil {
		return err
	}
	title, body := morningSummary(tasks, now.Format(domain.DateLayout), isOff)
	if title == "" {
		return nil
	}
	return m.system.Notify(Notice{Title: title, Body: body})
}

// summaryItem 은 아침 요약의 한 줄이 될 오늘의 항목이다.
type summaryItem struct {
	clock string // 정렬 · 앞머리에 쓰는 시각 (없으면 빈 글자)
	line  string
	order int // 0 시각 있음 · 1 오늘 마감 · 2 나머지
}

// morningSummary 는 아침 요약의 제목과 본문을 만든다. 알릴 것이 없으면 둘 다 빈 글자다.
//
//	12월 10일 (수) · 할 일 3 · 일정 2 · 기한 지남 2
//	09:00 팀 회의
//	14:00 고객사 통화
//	외 3건
//	기한 지남 · 주간 보고 작성 외 1건
//
// 오늘: 기간이 오늘에 걸친 것(끝낸 업무 빼고). 시각이 있는 것을 시간 순으로 먼저, 그다음 오늘 마감, 나머지 순이다.
// 본문은 4줄까지다. 기한 지난 업무가 있으면 마지막 줄을 쓰고, 오늘 것이 남은 줄에 다 들지 않으면 「외 N건」 줄을 둔다.
// 기한 지남: 마감이 지났는데 끝내지 않은 업무. 반복은 원본 대신 반복 날짜(예외 건이 없는 날짜)를 하나씩 센다.
func morningSummary(tasks []domain.Task, today string, isOff func(string) bool) (title, body string) {
	var items []summaryItem
	var overdue []string
	tasksToday, eventsToday := 0, 0
	add := func(t domain.Task, start, due string) {
		if due < today {
			if t.Kind == domain.KindTask {
				overdue = append(overdue, shorten(t.Title, summaryTitleRunes))
			}
			return
		}
		if start > today {
			return
		}
		if t.Kind == domain.KindEvent {
			eventsToday++
		} else {
			tasksToday++
		}
		name := shorten(t.Title, summaryTitleRunes)
		switch {
		case start == today && t.Time != "":
			items = append(items, summaryItem{clock: t.Time, line: t.Time + " " + name, order: 0})
		case due == today && t.Kind == domain.KindTask && t.DueTime != "":
			items = append(items, summaryItem{clock: t.DueTime, line: name + " · " + t.DueTime + " 마감", order: 0})
		case due == today && t.Kind == domain.KindTask:
			items = append(items, summaryItem{line: name + " · 오늘 마감", order: 1})
		default:
			items = append(items, summaryItem{line: name, order: 2})
		}
	}
	taken := domain.TakenDates(tasks)
	for _, t := range tasks {
		if t.Status == domain.StatusDone || t.Due == "" {
			continue
		}
		if !t.IsSeries() {
			add(t, t.Start, t.Due)
			continue
		}
		from := t.Start // 업무는 놓친 반복 날짜도 기한 지남으로 센다. 일정은 오늘 것만 본다
		if t.Kind == domain.KindEvent {
			from = today
		}
		for _, start := range t.OccurrenceStarts(from, today, taken[t.ID], isOff) {
			add(t, start, t.OccurrenceDue(start))
		}
	}
	slices.SortStableFunc(items, func(a, b summaryItem) int {
		if a.order != b.order {
			return a.order - b.order
		}
		return strings.Compare(a.clock, b.clock)
	})

	parts := []string{dayLabel(today)}
	if tasksToday > 0 {
		parts = append(parts, fmt.Sprintf("할 일 %d", tasksToday))
	}
	if eventsToday > 0 {
		parts = append(parts, fmt.Sprintf("일정 %d", eventsToday))
	}
	if len(overdue) > 0 {
		parts = append(parts, fmt.Sprintf("기한 지남 %d", len(overdue)))
	}
	if len(parts) == 1 {
		return "", ""
	}

	room := summaryLines // 오늘 것에 쓸 줄 수
	if len(overdue) > 0 {
		room--
	}
	lines := make([]string, 0, summaryLines)
	for i, it := range items {
		if len(items) > room && i == room-1 {
			lines = append(lines, fmt.Sprintf("외 %d건", len(items)-i))
			break
		}
		lines = append(lines, it.line)
	}
	if len(overdue) > 0 {
		line := "기한 지남 · " + overdue[0]
		if len(overdue) > 1 {
			line += fmt.Sprintf(" 외 %d건", len(overdue)-1)
		}
		lines = append(lines, line)
	}
	return strings.Join(parts, " · "), strings.Join(lines, "\n")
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
		if notifyErr := m.system.Notify(Notice{Title: "자동 백업을 하지 못했습니다", Body: err.Error()}); notifyErr != nil {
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
