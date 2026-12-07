package domain

import "time"

// 반복.
//
// 반복은 「원본」 한 건이 규칙으로 갖는다 (Repeat 가 빈 값이 아니고 SeriesID 가 0 인 건).
// 원본은 화면에 직접 나오지 않는다. 화면은 원본의 Start 부터 규칙대로 날짜를 펼쳐 그 날짜마다 같은 건을 그린다.
// 어느 날짜를 고치면(상태 · 날짜 옮기기 · 체크리스트 · 메모) 그 날짜의 「예외 건」이 생긴다:
// 원본을 복사한 평범한 업무 한 줄에 SeriesID(원본 번호)와 SeriesDate(원래 날짜)를 적은 것이다.
// 예외 건이 있는 날짜와 지운 날짜(Skips)는 펼칠 때 빠진다. RepeatUntil 이 있으면 그날까지만 펼친다.
//
// 화면의 펼치기(frontend/src/lib/core/repeat.ts)가 같은 규칙을 따른다. 바꾸면 둘 다 바꾸고,
// 두 쪽 테스트가 함께 읽는 testdata/repeat_cases.json 에 사례를 더한다.

// IsSeries 는 반복의 원본인지 알려 준다.
func (t Task) IsSeries() bool { return t.Repeat != RepeatNone && t.SeriesID == 0 }

// repeatLimit 는 잘못된 값으로 끝없이 도는 일을 막는 한도다 (매일 반복 기준 13년 남짓).
const repeatLimit = 5000

// OccurrenceStarts 는 원본의 반복 날짜 가운데 기간이 from ~ to 에 걸치는 것들의 시작일이다.
// 지운 날짜(Skips)와 taken 에 든 날짜(예외 건이 있는 날짜)는 뺀다. 원본이 아니면 비어 있다.
//   - 매일: 쉬는 날(isOff)을 건너뛴다. 원본의 첫 날짜는 쉬는 날이어도 넣는다 (사용자가 직접 고른 날이므로)
//   - 매주: 7일마다
//   - 매월: 첫 날짜와 같은 날. 그 달에 없는 날이면 말일로 당기고, 말일에서 시작했으면 늘 말일
//   - 매년: 첫 날짜와 같은 날. 없는 날(평년의 2/29)이면 2/28
//
// 날짜는 늘 첫 날짜에서 바로 계산한다 (앞 건에서 이어 계산하지 않는다). 그래서 1/30 매월은 2/28 다음에 3/30 이 된다.
func (t Task) OccurrenceStarts(from, to string, taken map[string]bool, isOff func(date string) bool) []string {
	if !t.IsSeries() || t.Start == "" {
		return nil
	}
	anchor, err := time.Parse(DateLayout, t.Start)
	if err != nil {
		return nil
	}
	due, err := time.Parse(DateLayout, t.Due)
	if err != nil {
		return nil
	}
	length := due.Sub(anchor)
	skipped := make(map[string]bool, len(t.Skips))
	for _, d := range t.Skips {
		skipped[d] = true
	}
	var out []string
	for step := 0; step <= repeatLimit; step++ {
		day := repeatDate(anchor, t.Repeat, step)
		if day.IsZero() {
			break
		}
		date := day.Format(DateLayout)
		if date > to || (t.RepeatUntil != "" && date > t.RepeatUntil) {
			break
		}
		if step > 0 && t.Repeat == RepeatDaily && isOff(date) {
			continue
		}
		if day.Add(length).Format(DateLayout) < from || skipped[date] || taken[date] {
			continue
		}
		out = append(out, date)
	}
	return out
}

// OccurrenceDue 는 시작일이 start 인 반복 날짜의 마감일이다 (원본의 기간 길이를 그대로 둔다).
func (t Task) OccurrenceDue(start string) string {
	return shiftDate(t.Due, t.Start, start)
}

// shiftDate 는 date 를 from 에서 to 로 옮긴 만큼 옮긴 날짜다. 날짜가 잘못되었으면 빈 글자다.
func shiftDate(date, from, to string) string {
	d, err1 := time.Parse(DateLayout, date)
	f, err2 := time.Parse(DateLayout, from)
	t, err3 := time.Parse(DateLayout, to)
	if err1 != nil || err2 != nil || err3 != nil {
		return ""
	}
	return t.Add(d.Sub(f)).Format(DateLayout)
}

// AddDays 는 날짜(YYYY-MM-DD)에 n 일을 더한다. 날짜가 잘못되었으면 빈 글자다.
func AddDays(date string, n int) string {
	d, err := time.Parse(DateLayout, date)
	if err != nil {
		return ""
	}
	return d.AddDate(0, 0, n).Format(DateLayout)
}

// repeatDate 는 첫 날짜(anchor)에서 step 번째 반복 날짜다. 매일은 쉬는 날을 거르기 전의 날짜다.
func repeatDate(anchor time.Time, repeat Repeat, step int) time.Time {
	switch repeat {
	case RepeatDaily:
		return anchor.AddDate(0, 0, step)
	case RepeatWeekly:
		return anchor.AddDate(0, 0, 7*step)
	case RepeatMonthly:
		return addMonths(anchor, step, true)
	case RepeatYearly:
		return addMonths(anchor, 12*step, false)
	}
	return time.Time{}
}

// addMonths 는 n 달 뒤의 같은 날을 돌려준다. 그 달에 없는 날이면 말일로 당긴다.
// keepLastDay 면 말일에서 시작한 것을 말일로 둔다 (매월 반복).
// ponytail: "말일"인지를 첫 날짜만 보고 판단하므로, 11/30 에서 시작한 매월 반복은 12/31 · 1/31 처럼 말일을 따라간다.
// 30일을 따로 기억하려면 tasks 에 열을 하나 더해야 한다.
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

// TakenDates 는 원본 번호마다 예외 건이 있는 반복 날짜의 모음이다 (OccurrenceStarts 의 taken).
func TakenDates(tasks []Task) map[int64]map[string]bool {
	out := map[int64]map[string]bool{}
	for _, t := range tasks {
		if t.SeriesID == 0 {
			continue
		}
		if out[t.SeriesID] == nil {
			out[t.SeriesID] = map[string]bool{}
		}
		out[t.SeriesID][t.SeriesDate] = true
	}
	return out
}
