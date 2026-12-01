package domain

import "testing"

func TestHolidays(t *testing.T) {
	names := map[string]string{
		"2026-12-25": "성탄절",
		"2026-02-17": "설날",
		"2026-07-17": "제헌절", // 2026년부터 공휴일
		"2025-07-17": "",
		"2027-02-09": "대체공휴일",
		"2027-05-13": "부처님오신날",
		"2028-05-01": "노동절", // 목록이 없는 해도 고정 공휴일은 안다
		"2028-02-01": "",
		"2026-12-24": "",
		"엉뚱한 값":      "",
	}
	for date, want := range names {
		if got := HolidayName(date); got != want {
			t.Errorf("HolidayName(%s) = %q, 기대 %q", date, got, want)
		}
	}

	// 2027년 월력요항의 공휴일은 24일이다 (일요일과 겹치는 날 포함).
	year := Holidays(2027, 2027)
	if len(year) != 24 || year["2027-09-15"] != "추석" {
		t.Fatalf("2027년 공휴일 %d일: %v", len(year), year)
	}
	if got := len(Holidays(2026, 2027)); got != 22+24 {
		t.Fatalf("두 해 합계 = %d", got)
	}

	if !IsOffDay("2026-12-26") || !IsOffDay("2026-12-25") || IsOffDay("2026-12-24") || IsOffDay("없음") {
		t.Fatal("쉬는 날 판단이 틀렸다")
	}
}

func TestNextOccurrence(t *testing.T) {
	base := Task{
		ID: 7, Kind: KindTask, Title: "주간보고 작성", Start: "2026-12-04", Due: "2026-12-04",
		Status: StatusTodo, Priority: PriorityHigh, Repeat: RepeatWeekly, HoldReason: "대기",
		ChipIDs: []int64{5}, Checks: []Check{{ID: 1, Text: "초안", Done: true}}, Logs: []Log{{Text: "메모"}},
	}

	// 기한 당일까지는 만들지 않는다. 기한이 지나면 다음 주 것을 만든다.
	if _, ok := base.NextOccurrence("2026-12-04"); ok {
		t.Fatal("기한이 지나기 전에는 다음 건을 만들지 않는다")
	}
	next, ok := base.NextOccurrence("2026-12-05")
	if !ok || next.Start != "2026-12-11" || next.Due != "2026-12-11" || next.Repeat != RepeatWeekly {
		t.Fatalf("다음 건 = %+v, %v", next, ok)
	}
	// 제목 · 우선순위 · 칩 · 단계는 가져가고, 상태 · 완료 표시 · 메모 · 멈춘 사유는 새로 시작한다.
	if next.ID != 0 || next.Title != base.Title || next.Priority != PriorityHigh || len(next.ChipIDs) != 1 ||
		next.Status != StatusTodo || next.HoldReason != "" || len(next.Logs) != 0 ||
		len(next.Checks) != 1 || next.Checks[0].Done || next.Checks[0].ID != 0 {
		t.Fatalf("다음 건의 내용 = %+v", next)
	}

	// 끝내면 기한 전이라도 바로 만든다.
	early := base
	early.Status = StatusDone
	if next, ok := early.NextOccurrence("2026-12-01"); !ok || next.Start != "2026-12-11" {
		t.Fatalf("일찍 끝낸 경우 = %+v, %v", next, ok)
	}
	// 오래 꺼 두었다 켜면 밀린 건을 건너뛰고 오늘 이후의 첫 건만 만든다.
	if next, _ := base.NextOccurrence("2026-12-27"); next.Start != "2027-01-01" {
		t.Fatalf("밀린 경우 = %s", next.Start)
	}
	// 여러 날짜리 업무를 일찍 끝내도 다음 건은 이 건의 마감 뒤에 시작한다 (겹치지 않는다).
	sprint := Task{Kind: KindTask, Title: "사흘짜리", Start: "2026-12-07", Due: "2026-12-09", Status: StatusDone, Repeat: RepeatDaily}
	if next, ok := sprint.NextOccurrence("2026-12-07"); !ok || next.Start != "2026-12-10" || next.Due != "2026-12-12" {
		t.Fatalf("매일 반복인 사흘짜리 = %s~%s, %v", next.Start, next.Due, ok)
	}
	long := Task{Kind: KindTask, Title: "열흘짜리", Start: "2026-12-01", Due: "2026-12-10", Status: StatusDone, Repeat: RepeatWeekly}
	if next, _ := long.NextOccurrence("2026-12-02"); next.Start != "2026-12-15" || next.Due != "2026-12-24" {
		t.Fatalf("매주 반복인 열흘짜리 = %s~%s", next.Start, next.Due)
	}
	// 반복이 없거나 날짜가 없으면 만들지 않는다.
	plain := base
	plain.Repeat = RepeatNone
	if _, ok := plain.NextOccurrence("2026-12-31"); ok {
		t.Fatal("반복이 없는 업무다")
	}

	cases := []struct {
		name       string
		start, due string
		repeat     Repeat
		today      string
		wantStart  string
		wantDue    string
	}{
		{"매일: 다음 날", "2026-12-01", "2026-12-01", RepeatDaily, "2026-12-02", "2026-12-02", "2026-12-02"},
		{"매일: 주말을 건너뛴다", "2026-12-04", "2026-12-04", RepeatDaily, "2026-12-05", "2026-12-07", "2026-12-07"},
		{"매일: 성탄절과 주말을 건너뛴다", "2026-12-24", "2026-12-24", RepeatDaily, "2026-12-25", "2026-12-28", "2026-12-28"},
		{"매주: 기간의 길이를 지킨다", "2026-12-03", "2026-12-08", RepeatWeekly, "2026-12-09", "2026-12-10", "2026-12-15"},
		{"매월: 같은 날", "2026-12-15", "2026-12-15", RepeatMonthly, "2026-12-16", "2027-01-15", "2027-01-15"},
		{"매월: 없는 날은 말일로", "2027-01-30", "2027-01-30", RepeatMonthly, "2027-01-31", "2027-02-28", "2027-02-28"},
		{"매월: 말일은 계속 말일", "2027-02-28", "2027-02-28", RepeatMonthly, "2027-03-01", "2027-03-31", "2027-03-31"},
		{"매월: 밀려도 날짜는 처음 날짜 기준", "2027-01-31", "2027-01-31", RepeatMonthly, "2027-03-05", "2027-03-31", "2027-03-31"},
	}
	for _, c := range cases {
		task := Task{Kind: KindEvent, Title: "x", Start: c.start, Due: c.due, Repeat: c.repeat}
		next, ok := task.NextOccurrence(c.today)
		if !ok || next.Start != c.wantStart || next.Due != c.wantDue {
			t.Errorf("%s: %s~%s (%v), 기대 %s~%s", c.name, next.Start, next.Due, ok, c.wantStart, c.wantDue)
		}
	}
}

func TestRepeatNeedsDate(t *testing.T) {
	weekly := RepeatWeekly
	undated := Task{Kind: KindTask, Title: "랙 위치 협의", Status: StatusTodo, Priority: PriorityNormal}
	if _, _, err := undated.Apply(TaskPatch{Repeat: &weekly}, "2026-12-01"); err == nil {
		t.Fatal("날짜 없는 업무에 반복을 켤 수 없다")
	}
	dated := undated
	dated.Start, dated.Due = "2026-12-04", "2026-12-04"
	repeating, _, err := dated.Apply(TaskPatch{Repeat: &weekly}, "2026-12-01")
	if err != nil || repeating.Repeat != RepeatWeekly {
		t.Fatalf("반복 켜기 = %+v, %v", repeating, err)
	}
	// 반복하는 업무를 날짜 미정으로 보낼 수 없다.
	empty := ""
	if _, _, err := repeating.Apply(TaskPatch{Start: &empty, Due: &empty}, "2026-12-01"); err == nil {
		t.Fatal("반복하는 업무의 날짜를 지울 수 없다")
	}
	bad := Repeat("yearly")
	if _, _, err := dated.Apply(TaskPatch{Repeat: &bad}, "2026-12-01"); err == nil {
		t.Fatal("알 수 없는 반복은 거절해야 한다")
	}
}

func TestSettings(t *testing.T) {
	s := DefaultSettings()
	if err := s.Validate(); err != nil || s.AutoStart || !s.CloseToTray || s.Hotkey != DefaultHotkey {
		t.Fatalf("기본 설정 = %+v, %v", s, err)
	}
	s.WeekFirst = 3
	if s.Validate() == nil {
		t.Fatal("주 시작 요일은 0 · 1 만 된다")
	}
	s = DefaultSettings()
	s.Hotkey = "  "
	if s.Normalized().Validate() == nil {
		t.Fatal("빈 단축키는 거절해야 한다")
	}
}
