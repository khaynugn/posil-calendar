package domain

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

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

	off := DefaultSettings()
	if !off.IsOffDay("2026-12-26") || !off.IsOffDay("2026-12-25") || off.IsOffDay("2026-12-24") || off.IsOffDay("없음") {
		t.Fatal("쉬는 날 판단이 틀렸다")
	}
	// 토요일에 일하고 공휴일에도 일하는 사람: 일요일만 쉰다.
	off.OffWeekdays, off.HolidaysOff = []int{0}, false
	if off.IsOffDay("2026-12-26") || off.IsOffDay("2026-12-25") || !off.IsOffDay("2026-12-27") {
		t.Fatal("쉬는 요일 · 공휴일 설정을 따르지 않았다")
	}
}

func TestOccurrenceStarts(t *testing.T) {
	isOff := DefaultSettings().IsOffDay
	// 반복 날짜 사례는 화면의 펼치기 테스트(frontend/src/lib/core/repeat.test.ts)와 함께 쓴다.
	raw, err := os.ReadFile("testdata/repeat_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Start, Due, From, To, Until string
		Repeat                            Repeat
		Skips, Taken, Want                []string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("사례 파일 읽기: %v", err)
	}
	for _, c := range cases {
		series := Task{Title: "x", Start: c.Start, Due: c.Due, Repeat: c.Repeat, RepeatUntil: c.Until, Skips: c.Skips}
		taken := map[string]bool{}
		for _, d := range c.Taken {
			taken[d] = true
		}
		got := series.OccurrenceStarts(c.From, c.To, taken, isOff)
		if !slices.Equal(got, c.Want) && !(len(got) == 0 && len(c.Want) == 0) {
			t.Errorf("%s: %v, 기대 %v", c.Name, got, c.Want)
		}
	}

	// 기간 길이는 원본을 따른다. 예외 건 · 평범한 업무는 펼치지 않는다.
	sprint := Task{Start: "2026-12-03", Due: "2026-12-08", Repeat: RepeatWeekly}
	if due := sprint.OccurrenceDue("2026-12-10"); due != "2026-12-15" {
		t.Fatalf("마감일 = %s", due)
	}
	exception := sprint
	exception.SeriesID = 3
	if exception.IsSeries() || len(exception.OccurrenceStarts("2026-12-01", "2026-12-31", nil, isOff)) != 0 {
		t.Fatal("예외 건은 원본이 아니다")
	}
	taken := TakenDates([]Task{{SeriesID: 3, SeriesDate: "2026-12-10"}, {ID: 3}, {SeriesID: 3, SeriesDate: "2026-12-17"}})
	if len(taken) != 1 || !taken[3]["2026-12-10"] || !taken[3]["2026-12-17"] {
		t.Fatalf("TakenDates = %v", taken)
	}
}

func TestSplitForSeries(t *testing.T) {
	title, status, start := "새 제목", StatusDone, "2026-12-09"
	series, seriesOK, one, oneOK := TaskPatch{Title: &title, Status: &status, Start: &start, Due: &start}.SplitForSeries()
	if !seriesOK || !oneOK || series.Title != &title || series.Status != nil || one.Status != &status || one.Start != &start || one.Title != nil {
		t.Fatalf("나누기 = %+v / %+v", series, one)
	}
	if _, seriesOK, _, oneOK := (TaskPatch{}).SplitForSeries(); seriesOK || oneOK {
		t.Fatal("빈 patch 는 고칠 것이 없다")
	}
}

func TestRepeatNeedsDate(t *testing.T) {
	weekly := RepeatWeekly
	undated := Task{Title: "랙 위치 협의", Status: StatusTodo}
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
	bad := Repeat("hourly")
	if _, _, err := dated.Apply(TaskPatch{Repeat: &bad}, "2026-12-01"); err == nil {
		t.Fatal("알 수 없는 반복은 거절해야 한다")
	}
}

func TestSettings(t *testing.T) {
	s := DefaultSettings()
	if err := s.Validate(); err != nil || s.AutoStart || !s.StartHidden || !s.CloseToTray || s.Hotkey != DefaultHotkey {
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
