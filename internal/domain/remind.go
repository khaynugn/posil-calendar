package domain

import (
	"fmt"
	"time"
)

// 항목 알림.
//
// 시각이 있는 업무 · 일정은 그 시각 몇 분 전에 알릴 수 있다 (Task.Remind).
// 기준 시각은 시작일의 시작 시각이고, 시작 시각 없이 마감 시각만 있으면 마감일의 마감 시각이다.
// 반복은 원본의 값이 반복 날짜마다 적용된다 (예외 건은 원본에서 복사한 자기 값을 쓴다).

const (
	// RemindOff 는 알리지 않는다는 값이다.
	RemindOff = -1
	// MaxRemind 는 가장 이른 알림이다 (30일 전, 분).
	MaxRemind = 30 * 24 * 60
	// AlarmGrace 는 시작(마감) 시각이 지난 뒤에도 놓친 알림을 띄우는 동안이다.
	// 꺼져 있던 사이 지난 알림은, 시작 전이거나 시작한 지 이만큼이 안 됐을 때만 켰을 때 띄운다.
	AlarmGrace = 10 * time.Minute
)

// validateRemind 는 알림 값이 RemindOff 이거나 0 ~ MaxRemind 분인지 확인한다.
func validateRemind(minutes int) error {
	if minutes == RemindOff || (minutes >= 0 && minutes <= MaxRemind) {
		return nil
	}
	return fmt.Errorf("알림은 30일 전까지만 정할 수 있습니다: %d분", minutes)
}

// Alarm 은 띄울 항목 알림 하나다.
type Alarm struct {
	Task  Task
	Start string    // 그 건의 시작일 (반복 원본이면 반복 날짜)
	At    time.Time // 기준 시각 (시작 또는 마감)
	ByDue bool      // 마감 시각이 기준인지
}

// alarmAt 은 시작일이 start 인 건(반복이면 그 반복 날짜)의 알림 기준 시각이다. 시각이 없으면 ok 가 false 다.
func (t Task) alarmAt(start string, loc *time.Location) (at time.Time, byDue, ok bool) {
	date, clock := start, t.Time
	if clock == "" {
		date, clock, byDue = t.Due, t.DueTime, true
		if t.IsSeries() {
			date = t.OccurrenceDue(start)
		}
	}
	if date == "" || clock == "" {
		return time.Time{}, false, false
	}
	at, err := time.ParseInLocation(DateLayout+" 15:04", date+" "+clock, loc)
	return at, byDue, err == nil
}

// DueAlarms 는 알림 시각이 after 보다 뒤이고 now 까지 온 알림들이다 (after 는 앞서 살핀 시각).
// 기준 시각이 지난 지 AlarmGrace 가 넘은 것, 끝낸 업무, 알림을 끈 건은 뺀다.
func DueAlarms(tasks []Task, after, now time.Time, isOff func(date string) bool) []Alarm {
	taken := TakenDates(tasks)
	var out []Alarm
	consider := func(t Task, start string) {
		at, byDue, ok := t.alarmAt(start, now.Location())
		if !ok {
			return
		}
		fire := at.Add(-time.Duration(t.Remind) * time.Minute)
		if fire.After(after) && !fire.After(now) && now.Before(at.Add(AlarmGrace)) {
			out = append(out, Alarm{Task: t, Start: start, At: at, ByDue: byDue})
		}
	}
	for _, t := range tasks {
		if t.Remind < 0 || t.Status == StatusDone || (t.Time == "" && t.DueTime == "") {
			continue
		}
		if !t.IsSeries() {
			consider(t, t.Start)
			continue
		}
		// 알림 시각이 (after, now] 에 드는 반복 날짜는 기준 시각이 after - 하루 ~ now + 알림 + 하루 사이에 있다.
		// 마감 기준이면 시작일이 기간 길이만큼 더 앞일 수 있어 그만큼 더 거슬러 본다.
		from := after.AddDate(0, 0, -1).Format(DateLayout)
		if f := shiftDate(t.Start, t.Due, from); f != "" && f < from {
			from = f
		}
		to := now.Add(time.Duration(t.Remind)*time.Minute).AddDate(0, 0, 1).Format(DateLayout)
		for _, start := range t.OccurrenceStarts(from, to, taken[t.ID], isOff) {
			consider(t, start)
		}
	}
	return out
}
