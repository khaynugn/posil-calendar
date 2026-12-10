package domain

import (
	"testing"
	"time"
)

func TestValidateRemind(t *testing.T) {
	for minutes, ok := range map[int]bool{RemindOff: true, 0: true, MaxRemind: true, -2: false, MaxRemind + 1: false} {
		if got := validateRemind(minutes) == nil; got != ok {
			t.Errorf("validateRemind(%d) 통과 = %v", minutes, got)
		}
	}
}

// 기간이 긴 반복은 마감 기준 알림의 시작일이 알림 날보다 며칠 앞이어도 찾아야 한다.
func TestDueAlarmsLongSeriesByDue(t *testing.T) {
	series := Task{ID: 1, Kind: KindTask, Title: "주간 정리", Start: "2026-12-07", Due: "2026-12-11", DueTime: "18:00", Repeat: RepeatWeekly, Remind: 30, Status: StatusTodo}
	clock := func(day, hour, minute int) time.Time { return time.Date(2026, 12, day, hour, minute, 0, 0, time.Local) }

	got := DueAlarms([]Task{series}, clock(18, 17, 0), clock(18, 17, 30), DefaultSettings().IsOffDay)
	if len(got) != 1 || !got[0].ByDue || !got[0].At.Equal(clock(18, 18, 0)) {
		t.Fatalf("알림 = %+v", got)
	}
}
