package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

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

func TestMorningSummary(t *testing.T) {
	w := newWorld(t, at(4, 4, 59)) // 12/4 금요일
	ctx := context.Background()
	for _, in := range []domain.TaskInput{
		{Title: "오늘 마감", Due: "2026-12-04"},
		{Title: "고객사 통화", Kind: domain.KindEvent, Start: "2026-12-04", Time: "14:00"},
		{Title: "팀 회의", Kind: domain.KindEvent, Start: "2026-12-04", Time: "09:00"},
		{Title: "견적 정리", Start: "2026-12-01", Due: "2026-12-04", DueTime: "18:00"},
		{Title: "이번 주 업무", Start: "2026-12-02", Due: "2026-12-08"},
		{Title: "지난 업무", Due: "2026-12-02"},
		{Title: "더 지난 업무", Due: "2026-12-01"},
		{Title: "다음 주 업무", Due: "2026-12-08"},
		{Title: "지난 일정", Kind: domain.KindEvent, Due: "2026-12-02"},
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
		t.Fatalf("5시 전에는 띄우지 않는다: %v", w.system.notices)
	}
	// 밤새 켜 둔 PC: 아무도 없는 05:00 에는 띄우지 않는다.
	w.system.idle = 8 * time.Hour
	w.clock = at(4, 5, 0)
	w.keeper.Tick(ctx)
	if len(w.system.notices) != 0 {
		t.Fatalf("자리에 없을 때 띄웠다: %v", w.system.notices)
	}
	// 5시 뒤 사용자가 자리에 있는 첫 Tick(그날 처음 켤 때 · 깨울 때 · 처음 만질 때)에 한 번만 띄운다.
	w.system.idle = 20 * time.Second
	w.clock = at(4, 10, 30)
	w.keeper.Tick(ctx)
	w.keeper.Tick(ctx)
	want := "12월 4일 (금) · 할 일 3 · 일정 2 · 기한 지남 2 | 09:00 팀 회의 / 14:00 고객사 통화 / 외 3건 / 기한 지남 · 지난 업무 외 1건"
	if len(w.system.notices) != 1 || w.system.notices[0] != want {
		t.Fatalf("알림 = %v", w.system.notices)
	}

	// 끄면 다음 날에는 띄우지 않는다.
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

func TestMorningSummaryShape(t *testing.T) {
	isOff := domain.DefaultSettings().IsOffDay
	today := "2026-12-04"
	task := func(title, start, due string) domain.Task {
		return domain.Task{Kind: domain.KindTask, Title: title, Start: start, Due: due, Status: domain.StatusTodo}
	}

	// 알릴 것이 없으면 띄우지 않는다.
	if title, _ := morningSummary([]domain.Task{task("다음 주", "2026-12-08", "2026-12-08")}, today, isOff); title != "" {
		t.Fatalf("빈 날 = %q", title)
	}
	// 4줄 안이면 마지막 줄을 쓰지 않는다. 긴 제목은 줄인다.
	long := strings.Repeat("가", 200)
	title, body := morningSummary([]domain.Task{task(long, today, today), task("둘", today, today)}, today, isOff)
	lines := strings.Split(body, "\n")
	if title != "12월 4일 (금) · 할 일 2" || len(lines) != 2 || len([]rune(lines[0])) != summaryTitleRunes+1+len([]rune(" · 오늘 마감")) {
		t.Fatalf("알림 = %q / %q", title, body)
	}
	// 5건이면 3줄 + 「외 2건」.
	var five []domain.Task
	for _, name := range []string{"가", "나", "다", "라", "마"} {
		five = append(five, task(name, today, today))
	}
	if _, body := morningSummary(five, today, isOff); body != "가 · 오늘 마감\n나 · 오늘 마감\n다 · 오늘 마감\n외 2건" {
		t.Fatalf("5건 = %q", body)
	}
	// 오늘 6건 + 기한 지남 1건: 「외 N건」은 오늘 것만 센다.
	six := append(five, task("바", today, today), task("지난 것", "2026-12-01", "2026-12-01"))
	if _, body := morningSummary(six, today, isOff); body != "가 · 오늘 마감\n나 · 오늘 마감\n외 4건\n기한 지남 · 지난 것" {
		t.Fatalf("6건 + 기한 지남 = %q", body)
	}
	// 기한 지난 것만 있어도 띄운다.
	if title, body := morningSummary([]domain.Task{task("지난 것", "2026-12-01", "2026-12-01")}, today, isOff); title != "12월 4일 (금) · 기한 지남 1" || body != "기한 지남 · 지난 것" {
		t.Fatalf("기한 지남만 = %q / %q", title, body)
	}
}

func TestMorningSummaryCountsRepeatDates(t *testing.T) {
	isOff := domain.DefaultSettings().IsOffDay
	tasks := []domain.Task{
		// 11/20 부터 매주 금요일: 11/20 은 끝낸 예외 건, 11/27 은 놓침, 12/4 는 오늘
		{ID: 1, Kind: domain.KindTask, Title: "주간보고", Start: "2026-11-20", Due: "2026-11-20", Repeat: domain.RepeatWeekly, Status: domain.StatusTodo},
		{ID: 2, Kind: domain.KindTask, Title: "주간보고", Start: "2026-11-20", Due: "2026-11-20", SeriesID: 1, SeriesDate: "2026-11-20", Status: domain.StatusDone},
		// 매일 반복하는 일정은 오늘 것만 센다 (지난 일정은 기한 지남이 아니다)
		{ID: 3, Kind: domain.KindEvent, Title: "스탠드업", Start: "2026-11-30", Due: "2026-11-30", Time: "09:30", Repeat: domain.RepeatDaily, Status: domain.StatusTodo},
	}
	title, body := morningSummary(tasks, "2026-12-04", isOff)
	if title != "12월 4일 (금) · 할 일 1 · 일정 1 · 기한 지남 1" || body != "09:30 스탠드업\n주간보고 · 오늘 마감\n기한 지남 · 주간보고" {
		t.Fatalf("알림 = %q / %q", title, body)
	}
}

func TestItemAlarms(t *testing.T) {
	w := newWorld(t, at(4, 8, 0)) // 12/4 금요일
	ctx := context.Background()
	settings, _ := w.settings.Get(ctx)
	settings.DueReminder = false // 아침 요약은 따로 본다
	if err := w.settings.Set(ctx, settings); err != nil {
		t.Fatal(err)
	}
	remind := func(in domain.TaskInput, minutes int) domain.Task {
		task, err := w.tasks.Create(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.tasks.Update(ctx, task.ID, domain.TaskPatch{Remind: &minutes}); err != nil {
			t.Fatal(err)
		}
		return task
	}
	w.keeper.Tick(ctx) // 처음 살피는 때: 이때부터 센다

	remind(domain.TaskInput{Title: "회의", Kind: domain.KindEvent, Start: "2026-12-04", Time: "09:00"}, 30)
	remind(domain.TaskInput{Title: "제출", Due: "2026-12-04", DueTime: "10:00"}, 60)
	remind(domain.TaskInput{Title: "정시", Kind: domain.KindEvent, Start: "2026-12-04", Time: "08:45"}, 0)
	remind(domain.TaskInput{Title: "알림 끔", Kind: domain.KindEvent, Start: "2026-12-04", Time: "08:40"}, domain.RemindOff)
	remind(domain.TaskInput{Title: "시각 없음", Due: "2026-12-04"}, 30)
	weekly := remind(domain.TaskInput{Title: "주간 회의", Kind: domain.KindEvent, Start: "2026-12-07", Time: "10:00"}, 24*60)
	every := domain.RepeatWeekly
	if err := w.tasks.Update(ctx, weekly.ID, domain.TaskPatch{Repeat: &every}); err != nil {
		t.Fatal(err)
	}

	step := func(day, hour, minute int, want ...string) {
		t.Helper()
		before := len(w.system.notices)
		w.clock = at(day, hour, minute)
		w.keeper.Tick(ctx)
		if got := w.system.notices[before:]; !slices.Equal(got, want) && (len(got) > 0 || len(want) > 0) {
			t.Fatalf("%d일 %02d:%02d 알림 = %v, 바란 것 %v", day, hour, minute, got, want)
		}
	}
	step(4, 8, 29)
	step(4, 8, 30, "회의 | 오늘 09:00 시작 · 30분 뒤")
	step(4, 8, 31)
	step(4, 8, 45, "정시 | 오늘 08:45 시작 · 지금")
	// 꺼져 있던 사이(08:46 ~ 09:30) 지난 것: 09:00 회의는 시작한 지 10분이 넘어 띄우지 않고, 10:00 제출(09:00 알림)은 띄운다.
	step(4, 9, 30, "제출 | 오늘 10:00 마감 · 30분 뒤")
	// 시계가 뒤로 가도 이미 띄운 알림을 다시 띄우지 않는다.
	step(4, 8, 44)
	step(4, 8, 45)
	step(4, 9, 31)
	// 반복은 반복 날짜마다 알린다 (하루 전).
	step(6, 10, 0, "주간 회의 | 내일 10:00 시작 · 1일 뒤")
	step(13, 10, 0, "주간 회의 | 내일 10:00 시작 · 1일 뒤")
	// 누르면 열 것: 예외 건은 그 번호, 반복 원본은 원본 번호와 반복 날짜
	series, _ := w.store.GetTask(ctx, weekly.ID)
	if got := w.system.targets[len(w.system.targets)-2:]; got[0] != fmt.Sprintf("%d@2026-12-07", weekly.ID) || got[1] != fmt.Sprintf("%d@2026-12-14", series.SeriesID) {
		t.Fatalf("누르면 열 것 = %v", got)
	}
}

func TestUntilWord(t *testing.T) {
	sec := time.Second
	for _, c := range []struct {
		left   time.Duration
		remind int
		want   string
	}{
		// 제때 뜬 것(Tick 이 알림 시각보다 1분 안쪽으로 늦음)은 화면의 알림 이름과 같은 단위
		{-time.Minute, 30, "지금"},
		{-20 * sec, 0, "지금"},
		{30*time.Minute - 42*sec, 30, "30분 뒤"},
		{90*time.Minute - 59*sec, 90, "90분 뒤"},
		{36*time.Hour - 18*sec, 36 * 60, "36시간 뒤"},
		{24*time.Hour - 5*sec, 24 * 60, "1일 뒤"},
		// 늦게 뜬 것(꺼져 있다 켬)
		{90 * time.Minute, 24 * 60, "1시간 30분 뒤"},
		{2 * time.Hour, 24 * 60, "2시간 뒤"},
		{26 * time.Hour, 30 * 24 * 60, "1일 2시간 뒤"},
		{3*24*time.Hour + 10*time.Minute, 30 * 24 * 60, "3일 뒤"},
	} {
		if got := untilWord(c.left, c.remind); got != c.want {
			t.Errorf("untilWord(%v, %d) = %q, 바란 것 %q", c.left, c.remind, got, c.want)
		}
	}
}
