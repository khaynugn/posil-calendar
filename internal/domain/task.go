// Package domain 은 업무 도구의 규칙을 담는다. DB 와 화면 틀(Wails)을 모른다.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Kind 는 항목의 종류다. 일정(반차 · 회의처럼 끝낼 필요가 없는 것)은 상태가 늘 대기이고 기한 지남에 잡히지 않는다.
type Kind string

const (
	KindTask  Kind = "task"
	KindEvent Kind = "event"
)

func (k Kind) Valid() bool { return k == KindTask || k == KindEvent }

// Status 는 업무의 진행 상태다.
type Status string

const (
	StatusTodo  Status = "todo"  // 대기
	StatusDoing Status = "doing" // 진행중
	StatusHold  Status = "hold"  // 멈춤
	StatusDone  Status = "done"  // 완료
)

// Repeat 은 반복 주기다.
type Repeat string

const (
	RepeatNone    Repeat = ""
	RepeatDaily   Repeat = "daily"
	RepeatWeekly  Repeat = "weekly"
	RepeatMonthly Repeat = "monthly"
	RepeatYearly  Repeat = "yearly"
)

// DateLayout 은 날짜를 글자로 주고받는 형식이다 (예: 2026-12-01).
const DateLayout = "2006-01-02"

// Check 는 업무의 세부 단계 하나다.
type Check struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// Log 는 업무에 남긴 날짜별 메모다. Auto 는 상태 변경처럼 프로그램이 남긴 기록이다.
type Log struct {
	ID   int64  `json:"id"`
	Date string `json:"date"`
	Text string `json:"text"`
	Auto bool   `json:"auto"`
}

// Task 는 업무 또는 일정 한 건이다. 일정은 Kind 만 다르고 나머지 값은 업무와 같다.
// Start · Due 는 둘 다 빈 글자("날짜 미정")이거나 둘 다 날짜이며 Start <= Due 다.
// Time 은 시작일의 시작 시각, DueTime 은 마감일의 끝나는 시각이다 ("HH:MM", 없으면 빈 글자).
// 하루짜리 업무도 DueTime 을 가질 수 있다 (같은 날 끝나는 시각). 날짜 미정이면 둘 다 언제나 빈 글자다.
// 하루짜리에서 DueTime 이 Time 보다 이르면 거절하지 않고 DueTime 을 지운다 (sameDayTimes):
// 기간을 하루로 줄이는 것(막대 끝 끌기, 마감 지우기)이 시각 때문에 거절되지 않게.
type Task struct {
	ID         int64  `json:"id"`
	Kind       Kind   `json:"kind"`
	Title      string `json:"title"`
	Start      string `json:"start"`
	Due        string `json:"due"`
	Time       string `json:"time"`
	DueTime    string `json:"dueTime"`
	Status     Status `json:"status"`
	Important  bool   `json:"important"` // 중요 표시 (별)
	HoldReason string `json:"holdReason"`
	Repeat     Repeat `json:"repeat"`
	DoneAt     string `json:"doneAt"` // 완료한 날짜, 완료가 아니면 빈 글자
	// 알림: 시작 시각(없으면 마감 시각) 몇 분 전에 알릴지. RemindOff(-1) 면 알리지 않고, 0 이면 정시다 (remind.go).
	// 새 업무는 늘 RemindOff 로 시작하고 상세에서 켠다.
	Remind int `json:"remind"`
	// 반복 (repeat.go). 원본은 RepeatUntil · Skips 를, 예외 건은 SeriesID · SeriesDate 를 쓴다.
	SeriesID    int64    `json:"seriesId"`    // 예외 건이면 원본 번호, 아니면 0
	SeriesDate  string   `json:"seriesDate"`  // 예외 건이 원래 있던 반복 날짜
	RepeatUntil string   `json:"repeatUntil"` // 원본의 마지막 반복 날짜. 빈 글자면 끝없음
	Skips       []string `json:"skips"`       // 원본에서 지운 반복 날짜들
	ChipIDs     []int64  `json:"chipIds"`
	Checks      []Check  `json:"checks"`
	Logs        []Log    `json:"logs"`
}

// TaskInput 은 새 업무를 만들 때 화면이 보내는 값이다.
type TaskInput struct {
	Kind      Kind    `json:"kind"`
	Title     string  `json:"title"`
	Start     string  `json:"start"`
	Due       string  `json:"due"`
	Time      string  `json:"time"`
	DueTime   string  `json:"dueTime"`
	Important bool    `json:"important"`
	ChipIDs   []int64 `json:"chipIds"`
}

// Normalized 는 앞뒤 공백을 지우고 비어 있는 값에 기본값을 채운 사본을 돌려준다.
func (in TaskInput) Normalized() TaskInput {
	in.Title = strings.TrimSpace(in.Title)
	if in.Kind == "" {
		in.Kind = KindTask
	}
	if in.Start != "" && in.Due == "" {
		in.Due = in.Start
	}
	if in.Due != "" && in.Start == "" {
		in.Start = in.Due
	}
	if in.Start == "" {
		in.Time, in.DueTime = "", ""
	}
	in.DueTime = sameDayDueTime(in.Start, in.Due, in.Time, in.DueTime)
	in.ChipIDs = uniqueIDs(in.ChipIDs) // 같은 칩이 두 번 오면 task_chips 기본 키에 걸린다
	return in
}

// sameDayDueTime 은 하루짜리 업무의 종료 시각이 시작 시각보다 이르면 빈 글자를, 아니면 dueTime 을 그대로 돌려준다.
// "HH:MM" 은 글자 순서가 시각 순서와 같아서 글자로 비교한다.
func sameDayDueTime(start, due, tm, dueTime string) string {
	if start != "" && start == due && tm != "" && dueTime != "" && dueTime < tm {
		return ""
	}
	return dueTime
}

// Validate 는 저장해도 되는 값인지 확인한다. Normalized 를 거친 값에 쓴다.
func (in TaskInput) Validate() error {
	if in.Title == "" {
		return errors.New("제목이 비어 있습니다")
	}
	if !in.Kind.Valid() {
		return fmt.Errorf("알 수 없는 종류: %q", in.Kind)
	}
	if err := validateTime(in.Time); err != nil {
		return err
	}
	if err := validateTime(in.DueTime); err != nil {
		return err
	}
	return ValidateRange(in.Start, in.Due)
}

// validateTime 은 시각이 비었거나 "HH:MM"(00:00 ~ 23:59)인지 확인한다.
func validateTime(s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse("15:04", s); err != nil || len(s) != 5 {
		return fmt.Errorf("시각 형식이 잘못되었습니다: %q", s)
	}
	return nil
}

func (s Status) Valid() bool {
	return s == StatusTodo || s == StatusDoing || s == StatusHold || s == StatusDone
}

func (r Repeat) Valid() bool {
	return r == RepeatNone || r == RepeatDaily || r == RepeatWeekly || r == RepeatMonthly || r == RepeatYearly
}

// ValidDate 는 YYYY-MM-DD 형식의 실제 날짜인지 알려준다.
func ValidDate(s string) bool {
	_, err := time.Parse(DateLayout, s)
	return err == nil
}

// ValidateRange 는 기간이 "둘 다 비었거나, 둘 다 날짜이고 시작 <= 마감"인지 확인한다.
func ValidateRange(start, due string) error {
	if start == "" && due == "" {
		return nil
	}
	if !ValidDate(start) || !ValidDate(due) {
		return fmt.Errorf("날짜 형식이 잘못되었습니다: %q ~ %q", start, due)
	}
	if start > due {
		return fmt.Errorf("시작일이 마감일보다 늦습니다: %s ~ %s", start, due)
	}
	return nil
}

// Label 은 상태를 화면 · 기록에 적을 때의 이름이다.
func (s Status) Label() string {
	switch s {
	case StatusTodo:
		return "대기"
	case StatusDoing:
		return "진행중"
	case StatusHold:
		return "멈춤"
	case StatusDone:
		return "완료"
	}
	return string(s)
}

// TaskPatch 는 업무의 일부만 고칠 때 화면이 보내는 값이다. nil 인 항목은 그대로 둔다.
// 날짜를 바꿀 때는 Start · Due 를 함께 보낸다 (둘 다 빈 글자면 날짜 미정).
type TaskPatch struct {
	Kind       *Kind   `json:"kind"` // 일정으로 바꾸면 상태가 대기로 돌아간다
	Title      *string `json:"title"`
	Start      *string `json:"start"`
	Due        *string `json:"due"`
	Time       *string `json:"time"`    // 빈 글자면 시각을 지운다
	DueTime    *string `json:"dueTime"` // 빈 글자면 마감 시각을 지운다
	Status     *Status `json:"status"`
	Important  *bool   `json:"important"`
	HoldReason *string `json:"holdReason"`
	Repeat     *Repeat `json:"repeat"`
	Remind     *int    `json:"remind"`  // RemindOff(-1) 면 끈다
	ChipIDs    []int64 `json:"chipIds"` // nil 이면 그대로, 빈 목록이면 모두 뗀다
}

// Apply 는 고친 사본을 돌려준다. 업무의 규칙(제목 · 기간 · 상태와 완료일)은 여기서만 판단한다.
// today 는 상태가 완료로 바뀔 때 완료일로 적는 날짜다.
// statusLog 는 상태가 바뀌었을 때 남길 기록 글이고, 바뀌지 않았으면 빈 글자다.
func (t Task) Apply(p TaskPatch, today string) (next Task, statusLog string, err error) {
	if p.Title != nil {
		if t.Title = strings.TrimSpace(*p.Title); t.Title == "" {
			return Task{}, "", errors.New("제목이 비어 있습니다")
		}
	}
	if p.Start != nil {
		t.Start = *p.Start
	}
	if p.Due != nil {
		t.Due = *p.Due
	}
	if err := ValidateRange(t.Start, t.Due); err != nil {
		return Task{}, "", err
	}
	if p.Time != nil {
		if err := validateTime(*p.Time); err != nil {
			return Task{}, "", err
		}
		t.Time = *p.Time
	}
	if p.DueTime != nil {
		if err := validateTime(*p.DueTime); err != nil {
			return Task{}, "", err
		}
		t.DueTime = *p.DueTime
	}
	// 시각은 날짜에 딸린 것이므로 날짜 미정이 되면 함께 지운다.
	if t.Start == "" {
		t.Time, t.DueTime = "", ""
	}
	t.DueTime = sameDayDueTime(t.Start, t.Due, t.Time, t.DueTime)
	if p.Repeat != nil {
		if !p.Repeat.Valid() {
			return Task{}, "", fmt.Errorf("알 수 없는 반복: %q", *p.Repeat)
		}
		t.Repeat = *p.Repeat
	}
	// 반복 날짜는 첫 날짜에서 계산하므로, 반복하는 건에는 날짜가 있어야 한다.
	if t.Repeat != RepeatNone && t.Start == "" {
		return Task{}, "", errors.New("반복하는 업무에는 날짜가 필요합니다")
	}
	if p.Important != nil {
		t.Important = *p.Important
	}
	if p.Remind != nil {
		if err := validateRemind(*p.Remind); err != nil {
			return Task{}, "", err
		}
		t.Remind = *p.Remind
	}
	if p.HoldReason != nil {
		t.HoldReason = strings.TrimSpace(*p.HoldReason)
	}
	if p.ChipIDs != nil {
		t.ChipIDs = uniqueIDs(p.ChipIDs)
	}
	if p.Kind != nil {
		if !p.Kind.Valid() {
			return Task{}, "", fmt.Errorf("알 수 없는 종류: %q", *p.Kind)
		}
		t.Kind = *p.Kind
		if t.Kind == KindEvent {
			t.Status, t.DoneAt, t.HoldReason = StatusTodo, "", ""
		}
	}
	if p.Status != nil && *p.Status != t.Status {
		if t.Kind == KindEvent {
			return Task{}, "", errors.New("일정에는 상태가 없습니다")
		}
		if !p.Status.Valid() {
			return Task{}, "", fmt.Errorf("알 수 없는 상태: %q", *p.Status)
		}
		statusLog = "상태 " + t.Status.Label() + " → " + p.Status.Label()
		t.Status = *p.Status
		t.DoneAt = ""
		if t.Status == StatusDone {
			t.DoneAt = today
		}
	}
	return t, statusLog, nil
}

// uniqueIDs 는 순서를 지키면서 겹치는 번호를 뺀다.
func uniqueIDs(ids []int64) []int64 {
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// SplitForSeries 는 반복 날짜 하나를 고치는 patch 를 둘로 나눈다.
//   - series: 반복 전체에 적용하는 값 (종류 · 제목 · 시각 · 알림 · 중요 · 칩). 반복 주기(Repeat)는 따로 다룬다
//   - one: 그 날에만 적용하는 값 (날짜 · 상태 · 멈춘 사유)
//
// 비어 있으면(고칠 값이 없으면) 각각 ok 가 false 다.
func (p TaskPatch) SplitForSeries() (series TaskPatch, seriesOK bool, one TaskPatch, oneOK bool) {
	series = TaskPatch{Kind: p.Kind, Title: p.Title, Time: p.Time, DueTime: p.DueTime, Remind: p.Remind, Important: p.Important, ChipIDs: p.ChipIDs}
	one = TaskPatch{Start: p.Start, Due: p.Due, Status: p.Status, HoldReason: p.HoldReason}
	seriesOK = p.Kind != nil || p.Title != nil || p.Time != nil || p.DueTime != nil || p.Remind != nil || p.Important != nil || p.ChipIDs != nil
	oneOK = p.Start != nil || p.Due != nil || p.Status != nil || p.HoldReason != nil
	return series, seriesOK, one, oneOK
}
