package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"posil-calendar/internal/domain"
)

func TestSettingsService(t *testing.T) {
	w := newWorld(t, at(1, 10, 0))
	ctx := context.Background()

	got, err := w.settings.Get(ctx)
	if err != nil || !reflect.DeepEqual(got, domain.DefaultSettings()) {
		t.Fatalf("처음 설정 = %+v, %v", got, err)
	}

	next := got
	next.WeekFirst, next.Hotkey, next.AutoStart, next.CloseToTray = 1, "Ctrl+Shift+K", true, false
	next.BackupDir = `C:\몰래 바꾼 폴더` // 백업 폴더는 이 길로는 바뀌지 않는다
	if err := w.settings.Set(ctx, next); err != nil {
		t.Fatal(err)
	}
	saved, _ := w.settings.Get(ctx)
	if saved.WeekFirst != 1 || saved.Hotkey != "Ctrl+Shift+K" || !saved.AutoStart || saved.CloseToTray || saved.BackupDir != "" {
		t.Fatalf("저장된 설정 = %+v", saved)
	}
	// 바뀐 것만 Windows 에 반영한다.
	if len(w.system.hotkeys) != 1 || w.system.hotkeys[0] != domain.DefaultHotkey+" → Ctrl+Shift+K" || len(w.system.autoStart) != 1 || len(w.system.closeToTray) != 1 {
		t.Fatalf("Windows 에 반영한 것 = %+v", w.system)
	}
	if len(w.events.events) != 1 || w.events.events[0] != EventSettingsChanged {
		t.Fatalf("알림 = %v", w.events.events)
	}

	// 단축키를 잡지 못하면 아무것도 저장하지 않는다.
	w.system.hotkeyErr = errors.New("다른 프로그램이 쓰는 단축키입니다")
	failed := saved
	failed.Hotkey, failed.WeekFirst = "Ctrl+Alt+N", 0
	if err := w.settings.Set(ctx, failed); err == nil {
		t.Fatal("단축키 등록 실패를 알려야 한다")
	}
	if after, _ := w.settings.Get(ctx); !reflect.DeepEqual(after, saved) {
		t.Fatalf("실패한 변경이 저장됐다: %+v", after)
	}
	bad := saved
	bad.WeekFirst = 5
	if err := w.settings.Set(ctx, bad); err == nil {
		t.Fatal("잘못된 값은 거절해야 한다")
	}
}

func TestRepeatFlow(t *testing.T) {
	w := newWorld(t, at(1, 10, 0)) // 12/1 화요일
	ctx := context.Background()
	weekly, daily, none := domain.RepeatWeekly, domain.RepeatDaily, domain.RepeatNone
	done := domain.StatusDone
	byID := func(id int64) domain.Task {
		task, err := w.store.GetTask(ctx, id)
		if err != nil {
			t.Fatalf("업무 %d: %v", id, err)
		}
		return task
	}

	// 반복을 켜면 사본이 생기지 않는다: 이 건은 첫 날짜의 예외 건이 되고 원본(규칙)이 하나 생긴다.
	report, _ := w.tasks.Create(ctx, domain.TaskInput{Title: "주간보고 작성", Due: "2026-12-04"})
	if err := w.tasks.Update(ctx, report.ID, domain.TaskPatch{Repeat: &weekly}); err != nil {
		t.Fatal(err)
	}
	report = byID(report.ID)
	series := byID(report.SeriesID)
	if !series.IsSeries() || report.SeriesDate != "2026-12-04" {
		t.Fatalf("반복 켜기 = %+v / %+v", report, series)
	}
	// 날이 지나도 새 줄은 생기지 않는다.
	w.clock = at(8, 9, 0)
	w.keeper.Tick(ctx)
	if list, _ := w.tasks.List(ctx); len(list) != 2 {
		t.Fatalf("업무 %d건", len(list))
	}

	// 반복 날짜는 열 때 예외 건이 된다. 같은 날짜는 같은 건, 반복 날짜가 아니면 거절한다.
	next, err := w.tasks.Occurrence(ctx, series.ID, "2026-12-11")
	if err != nil || next.SeriesID != series.ID || next.Start != "2026-12-11" {
		t.Fatalf("12/11 = %+v, %v", next, err)
	}
	if again, err := w.tasks.Occurrence(ctx, series.ID, "2026-12-11"); err != nil || again.ID != next.ID {
		t.Fatalf("다시 열기 = %d, %v", again.ID, err)
	}
	if _, err := w.tasks.Occurrence(ctx, series.ID, "2026-12-12"); err == nil {
		t.Fatal("반복 날짜가 아닌 날은 거절해야 한다")
	}

	// 제목은 반복 전체(원본 · 오늘 이후의 예외 건)에, 상태는 그 날에만 적용한다. 지난 12/4 건은 그때 제목으로 남는다.
	title := "주간보고"
	if err := w.tasks.Update(ctx, next.ID, domain.TaskPatch{Title: &title, Status: &done}); err != nil {
		t.Fatal(err)
	}
	if got := byID(series.ID); got.Title != title || got.Status != domain.StatusTodo {
		t.Fatalf("원본 = %+v", got)
	}
	if got := byID(next.ID); got.Title != title || got.Status != domain.StatusDone {
		t.Fatalf("12/11 = %+v", got)
	}
	if got := byID(report.ID); got.Title != "주간보고 작성" || got.Status != domain.StatusTodo {
		t.Fatalf("지난 12/4 = %+v", got)
	}
	// 지난 날짜의 건에서 고치면 그 건 · 원본 · 오늘 이후의 예외 건에 적용한다.
	title = "주간 보고"
	if err := w.tasks.Update(ctx, report.ID, domain.TaskPatch{Title: &title}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{report.ID, series.ID, next.ID} {
		if got := byID(id); got.Title != title {
			t.Fatalf("지난 건에서 제목 고치기: %d = %q", id, got.Title)
		}
	}

	// 반복 주기는 원본에서 바뀐다.
	if err := w.tasks.Update(ctx, next.ID, domain.TaskPatch{Repeat: &daily}); err != nil || byID(series.ID).Repeat != daily {
		t.Fatalf("주기 바꾸기 = %v", err)
	}

	// 반복 끄기: 그 날 앞날까지만 반복하고, 이 건은 평범한 업무로 남는다.
	later, _ := w.tasks.Occurrence(ctx, series.ID, "2026-12-15")
	if err := w.tasks.Update(ctx, later.ID, domain.TaskPatch{Repeat: &none}); err != nil {
		t.Fatal(err)
	}
	if got := byID(series.ID); got.RepeatUntil != "2026-12-14" {
		t.Fatalf("끈 뒤 원본 = %+v", got)
	}
	if got := byID(later.ID); got.SeriesID != 0 || got.Repeat != none {
		t.Fatalf("끈 건 = %+v", got)
	}

	// 지우기: 이 날만 → 지운 날짜로 남음, 이 날부터 → 그 앞날까지, 모두 → 원본과 예외 건 모두.
	monday, _ := w.tasks.Occurrence(ctx, series.ID, "2026-12-14")
	if err := w.tasks.DeleteOccurrence(ctx, monday.ID, DeleteOne); err != nil || !slices.Contains(byID(series.ID).Skips, "2026-12-14") {
		t.Fatalf("이 날만 = %v", err)
	}
	friday, _ := w.tasks.Occurrence(ctx, series.ID, "2026-12-11")
	if err := w.tasks.DeleteOccurrence(ctx, friday.ID, DeleteFollowing); err != nil || byID(series.ID).RepeatUntil != "2026-12-10" {
		t.Fatalf("이 날부터 = %v", err)
	}
	first, _ := w.tasks.Occurrence(ctx, series.ID, "2026-12-07")
	if err := w.tasks.DeleteOccurrence(ctx, first.ID, DeleteAll); err != nil {
		t.Fatal(err)
	}
	list, _ := w.tasks.List(ctx)
	if len(list) != 1 || list[0].ID != later.ID {
		t.Fatalf("모두 지운 뒤 = %+v", list)
	}

	// 매일 반복은 설정의 쉬는 요일을 따른다: 토요일에 일하면 토요일도 반복 날짜다.
	settings, _ := w.settings.Get(ctx)
	settings.OffWeekdays = []int{0}
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}
	check, _ := w.tasks.Create(ctx, domain.TaskInput{Title: "일일 점검", Start: "2026-12-04"})
	if err := w.tasks.Update(ctx, check.ID, domain.TaskPatch{Repeat: &daily}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.tasks.Occurrence(ctx, byID(check.ID).SeriesID, "2026-12-05"); err != nil {
		t.Fatalf("토요일 = %v", err)
	}
}

func TestDueReminder(t *testing.T) {
	w := newWorld(t, at(4, 8, 59)) // 12/4 금요일
	ctx := context.Background()
	for _, in := range []domain.TaskInput{
		{Title: "오늘 마감", Due: "2026-12-04"},
		{Title: "지난 업무", Due: "2026-12-02"},
		{Title: "더 지난 업무", Due: "2026-12-01"},
		{Title: "아주 지난 업무", Due: "2026-11-27"},
		{Title: "다음 주 업무", Due: "2026-12-08"},
		{Title: "날짜 없는 업무"},
	} {
		if _, err := w.tasks.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	finished, _ := w.tasks.Create(ctx, domain.TaskInput{Title: "이미 끝낸 업무", Due: "2026-12-04"})
	done := domain.StatusDone
	if err := w.tasks.Update(ctx, finished.ID, domain.TaskPatch{Status: &done}); err != nil {
		t.Fatal(err)
	}

	w.keeper.Tick(ctx)
	if len(w.system.notices) != 0 {
		t.Fatalf("9시 전에는 알리지 않는다: %v", w.system.notices)
	}
	w.clock = at(4, 9, 0)
	w.keeper.Tick(ctx)
	w.keeper.Tick(ctx)
	want := "오늘 기한 1건 · 기한 지남 3건 | 오늘 마감 / 지난 업무 / 더 지난 업무 / 외 1건"
	if len(w.system.notices) != 1 || w.system.notices[0] != want {
		t.Fatalf("알림 = %v", w.system.notices)
	}

	// 알림을 끄면 다음 날에는 띄우지 않는다.
	settings, _ := w.settings.Get(ctx)
	settings.DueReminder = false
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}
	w.clock = at(5, 9, 30)
	w.keeper.Tick(ctx)
	if len(w.system.notices) != 1 {
		t.Fatalf("끈 뒤의 알림 = %v", w.system.notices)
	}
}

func TestDueSummaryShortensLongTitles(t *testing.T) {
	long := strings.Repeat("가", 200)
	title, body := dueSummary([]domain.Task{{Title: long, Due: "2026-12-04", Status: domain.StatusTodo}}, "2026-12-04", domain.DefaultSettings().IsOffDay)
	if title != "오늘 기한 1건" || len([]rune(body)) != reminderTitleRunes+1 || !strings.HasSuffix(body, "…") {
		t.Fatalf("알림 = %q | %d글자", title, len([]rune(body)))
	}
}

func TestDueSummaryCountsRepeatDates(t *testing.T) {
	isOff := domain.DefaultSettings().IsOffDay
	tasks := []domain.Task{
		// 11/20 부터 매주 금요일: 11/20 은 끝낸 예외 건, 11/27 은 놓침, 12/4 는 오늘
		{ID: 1, Title: "주간보고", Start: "2026-11-20", Due: "2026-11-20", Repeat: domain.RepeatWeekly, Status: domain.StatusTodo},
		{ID: 2, Title: "주간보고", Start: "2026-11-20", Due: "2026-11-20", SeriesID: 1, SeriesDate: "2026-11-20", Status: domain.StatusDone},
		// 일정의 반복은 알리지 않는다
		{ID: 3, Kind: domain.KindEvent, Title: "팀 회의", Start: "2026-11-30", Due: "2026-11-30", Repeat: domain.RepeatDaily, Status: domain.StatusTodo},
	}
	if title, body := dueSummary(tasks, "2026-12-04", isOff); title != "오늘 기한 1건 · 기한 지남 1건" || body != "주간보고\n주간보고" {
		t.Fatalf("알림 = %q / %q", title, body)
	}
}
