package service

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"work-planner/internal/domain"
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
	weekly, daily := domain.RepeatWeekly, domain.RepeatDaily

	report, _ := w.tasks.Create(ctx, domain.TaskInput{Title: "주간보고 작성", Due: "2026-12-04"})
	meeting, _ := w.tasks.Create(ctx, domain.TaskInput{Title: "아침 회의", Start: "2026-12-01"})
	// 반복을 켠 것만으로는 다음 건이 생기지 않는다 (기한이 아직 안 지났다).
	if next, err := w.tasks.Update(ctx, report.ID, domain.TaskPatch{Repeat: &weekly}); err != nil || next != "" {
		t.Fatalf("반복 켜기 = %q, %v", next, err)
	}
	if _, err := w.tasks.Update(ctx, meeting.ID, domain.TaskPatch{Repeat: &daily}); err != nil {
		t.Fatal(err)
	}
	w.keeper.Tick(ctx)
	if list, _ := w.tasks.List(ctx); len(list) != 2 {
		t.Fatalf("아직 다음 건이 생기면 안 된다: %d건", len(list))
	}

	// 끝내면 다음 주 것이 바로 생기고, 그 시작일을 돌려준다.
	done := domain.StatusDone
	next, err := w.tasks.Update(ctx, report.ID, domain.TaskPatch{Status: &done})
	if err != nil || next != "2026-12-11" {
		t.Fatalf("끝낸 뒤 다음 건 = %q, %v", next, err)
	}

	// 날이 바뀌면 기한이 지난 반복의 다음 건이 생긴다. 같은 날 여러 번 살펴도 한 번만 만든다.
	w.clock = at(2, 8, 0)
	w.keeper.Tick(ctx)
	w.keeper.Tick(ctx)
	list, _ := w.tasks.List(ctx)
	var repeating []string
	for _, task := range list {
		if task.Repeat != domain.RepeatNone {
			repeating = append(repeating, task.Title+" "+task.Start)
		}
	}
	if len(list) != 4 || strings.Join(repeating, ", ") != "주간보고 작성 2026-12-11, 아침 회의 2026-12-02" {
		t.Fatalf("업무 %d건, 반복이 켜진 건 = %v", len(list), repeating)
	}

	// 매일 반복은 설정의 쉬는 요일을 따른다: 토요일에 일하면 금요일 다음 건이 토요일에 생긴다.
	settings, _ := w.settings.Get(ctx)
	settings.OffWeekdays = []int{0}
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}
	friday, _ := w.tasks.Create(ctx, domain.TaskInput{Title: "일일 점검", Start: "2026-12-04"})
	if _, err := w.tasks.Update(ctx, friday.ID, domain.TaskPatch{Repeat: &daily}); err != nil {
		t.Fatal(err)
	}
	if next, err := w.tasks.Update(ctx, friday.ID, domain.TaskPatch{Status: &done}); err != nil || next != "2026-12-05" {
		t.Fatalf("토요일에 일하는 매일 반복의 다음 건 = %q, %v", next, err)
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
	if _, err := w.tasks.Update(ctx, finished.ID, domain.TaskPatch{Status: &done}); err != nil {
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
	title, body := dueSummary([]domain.Task{{Title: long, Due: "2026-12-04", Status: domain.StatusTodo}}, "2026-12-04")
	if title != "오늘 기한 1건" || len([]rune(body)) != reminderTitleRunes+1 || !strings.HasSuffix(body, "…") {
		t.Fatalf("알림 = %q | %d글자", title, len([]rune(body)))
	}
}
