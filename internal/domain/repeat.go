package domain

import "time"

// 반복 업무.
//
// 규칙은 하나다: 반복이 켜진 건(Repeat 가 빈 값이 아닌 건)이 그 반복의 "지금 건"이다.
// 지금 건을 끝내거나 그 기한이 지나면 다음 건을 만들고, 반복 표시는 다음 건으로 넘어간다.
// 그래서 반복이 켜진 건은 언제나 하나뿐이고(앞으로 할 건), 끝냈거나 지나간 건들은 평범한 업무로 남는다.
// 반복을 멈추려면 지금 건의 반복을 끄거나 그 건을 지운다.

// NextOccurrence 는 이 건의 다음 건을 돌려준다. 아직 만들 때가 아니면 ok 가 false 다.
// isOff 는 쉬는 날인지 알려 주는 함수다 (Settings.IsOffDay). 매일 반복이 그날을 건너뛴다.
// 다음 건은 today 이후이면서 이 건의 마감 뒤에 시작한다.
//   - today 이후: 프로그램을 오래 꺼 두었다 켜도 밀린 건이 줄줄이 생기지 않는다.
//   - 마감 뒤: 여러 날짜리 업무를 일찍 끝내도(매일 반복인 사흘짜리 등) 다음 건이 이 건과 겹치지 않는다.
func (t Task) NextOccurrence(today string, isOff func(date string) bool) (next Task, ok bool) {
	if t.Repeat == RepeatNone || t.Start == "" {
		return Task{}, false
	}
	finished := t.Status == StatusDone
	if !finished && t.Due >= today {
		return Task{}, false
	}
	start, err := time.Parse(DateLayout, t.Start)
	if err != nil {
		return Task{}, false
	}
	due, err := time.Parse(DateLayout, t.Due)
	if err != nil {
		return Task{}, false
	}
	nextStart := nextRepeatDate(start, t.Repeat, max(today, due.AddDate(0, 0, 1).Format(DateLayout)), isOff)
	if nextStart.IsZero() {
		return Task{}, false
	}

	checks := make([]Check, len(t.Checks))
	for i, c := range t.Checks {
		checks[i] = Check{Text: c.Text} // 단계는 그대로 가져가되 모두 안 끝낸 상태로
	}
	return Task{
		Kind:      t.Kind,
		Title:     t.Title,
		Start:     nextStart.Format(DateLayout),
		Due:       nextStart.Add(due.Sub(start)).Format(DateLayout), // 기간의 길이는 그대로
		Time:      t.Time,
		DueTime:   t.DueTime,
		Status:    StatusTodo,
		Important: t.Important,
		Repeat:    t.Repeat,
		ChipIDs:   append([]int64{}, t.ChipIDs...),
		Checks:    checks,
		Logs:      []Log{},
	}, true
}

// nextRepeatDate 는 from 다음의 반복 날짜 중 earliest 이상인 첫 날짜를 돌려준다.
//   - 매일: 쉬는 날(isOff)을 건너뛴 다음 날
//   - 매주: 7일 뒤
//   - 매월: 다음 달 같은 날. 그 달에 없는 날이면 말일로 당기고, 말일에서 시작했으면 계속 말일로 둔다
//   - 매년: 1년 뒤 같은 날. 없는 날(평년의 2/29)이면 2/28 로 당긴다. 매월과 달리 말일을 따라가지 않는다 (2/28 이 윤년에 2/29 로 옮겨 가지 않게)
//
// 화면의 예정 미리보기(frontend/src/lib/core/repeat.ts)가 같은 규칙을 따른다. 바꾸면 둘 다 바꾸고,
// 두 쪽 테스트가 함께 읽는 testdata/repeat_cases.json 에 사례를 더한다.
func nextRepeatDate(from time.Time, repeat Repeat, earliest string, isOff func(date string) bool) time.Time {
	const limit = 5000 // 잘못된 값으로 끝없이 도는 일을 막는다 (매일 반복 기준 13년 남짓)
	candidate := func(step int) time.Time {
		switch repeat {
		case RepeatDaily:
			return from.AddDate(0, 0, step)
		case RepeatWeekly:
			return from.AddDate(0, 0, 7*step)
		case RepeatMonthly:
			return addMonths(from, step, true)
		case RepeatYearly:
			return addMonths(from, 12*step, false)
		}
		return time.Time{}
	}
	for step := 1; step <= limit; step++ {
		day := candidate(step)
		if day.IsZero() {
			return time.Time{}
		}
		date := day.Format(DateLayout)
		if date < earliest || (repeat == RepeatDaily && isOff(date)) {
			continue
		}
		return day
	}
	return time.Time{}
}

// addMonths 는 n 달 뒤의 같은 날을 돌려준다. 그 달에 없는 날이면 말일로 당긴다.
// keepLastDay 면 말일에서 시작한 것을 말일로 둔다 (매월 반복).
// ponytail: "말일"인지를 날짜만 보고 판단하므로, 그 달의 마지막 날에 놓인 매월 반복은 다음 달부터 말일을 따라간다.
// 매년 반복은 말일을 따라가지 않아, 2/29 에서 시작하면 평년에 2/28 이 된 뒤로 2/28 에 머문다.
// 30일인 달의 30일(11/30 → 12/31)과 2월을 지난 29 · 30일(1/30 → 2/28 → 3/31)이 그렇다.
// 반복을 켠 날의 "일"을 따로 기억해야 풀 수 있고, 그때는 tasks 에 열을 하나 더한다.
func addMonths(from time.Time, n int, keepLastDay bool) time.Time {
	firstOfTarget := time.Date(from.Year(), from.Month()+time.Month(n), 1, 0, 0, 0, 0, from.Location())
	lastDay := firstOfTarget.AddDate(0, 1, -1).Day()
	fromIsLastDay := keepLastDay && from.AddDate(0, 0, 1).Month() != from.Month()
	day := from.Day()
	if fromIsLastDay || day > lastDay {
		day = lastDay
	}
	return time.Date(firstOfTarget.Year(), firstOfTarget.Month(), day, 0, 0, 0, 0, from.Location())
}
