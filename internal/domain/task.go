// Package domain 은 업무 도구의 규칙을 담는다. DB 와 화면 틀(Wails)을 모른다.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Kind 는 달력에 올라가는 항목의 종류다.
type Kind string

const (
	KindTask  Kind = "task"  // 상태가 있는 업무
	KindEvent Kind = "event" // 회의 · 휴가처럼 상태가 없는 일정
)

// Status 는 업무의 진행 상태다.
type Status string

const (
	StatusTodo  Status = "todo"  // 대기
	StatusDoing Status = "doing" // 진행중
	StatusHold  Status = "hold"  // 멈춤
	StatusDone  Status = "done"  // 완료
)

// Priority 는 우선순위다. 숫자가 작을수록 높다.
type Priority int

const (
	PriorityHigh   Priority = 1
	PriorityNormal Priority = 2
	PriorityLow    Priority = 3
)

// Repeat 은 반복 주기다.
type Repeat string

const (
	RepeatNone    Repeat = ""
	RepeatDaily   Repeat = "daily"
	RepeatWeekly  Repeat = "weekly"
	RepeatMonthly Repeat = "monthly"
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

// Task 는 업무 또는 일정 한 건이다.
// Start · Due 는 둘 다 빈 글자("날짜 미정")이거나 둘 다 날짜이며 Start <= Due 다.
type Task struct {
	ID         int64    `json:"id"`
	Kind       Kind     `json:"kind"`
	Title      string   `json:"title"`
	Start      string   `json:"start"`
	Due        string   `json:"due"`
	Time       string   `json:"time"` // 일정 시각 "HH:MM", 없으면 빈 글자
	Status     Status   `json:"status"`
	Priority   Priority `json:"priority"`
	HoldReason string   `json:"holdReason"`
	Repeat     Repeat   `json:"repeat"`
	DoneAt     string   `json:"doneAt"` // 완료한 날짜, 완료가 아니면 빈 글자
	ChipIDs    []int64  `json:"chipIds"`
	Checks     []Check  `json:"checks"`
	Logs       []Log    `json:"logs"`
}

// TaskInput 은 새 업무를 만들 때 화면이 보내는 값이다.
type TaskInput struct {
	Kind     Kind     `json:"kind"`
	Title    string   `json:"title"`
	Start    string   `json:"start"`
	Due      string   `json:"due"`
	Time     string   `json:"time"`
	Priority Priority `json:"priority"`
	ChipIDs  []int64  `json:"chipIds"`
}

// Normalized 는 앞뒤 공백을 지우고 비어 있는 값에 기본값을 채운 사본을 돌려준다.
func (in TaskInput) Normalized() TaskInput {
	in.Title = strings.TrimSpace(in.Title)
	if in.Kind == "" {
		in.Kind = KindTask
	}
	if in.Priority == 0 {
		in.Priority = PriorityNormal
	}
	if in.Start != "" && in.Due == "" {
		in.Due = in.Start
	}
	if in.Due != "" && in.Start == "" {
		in.Start = in.Due
	}
	return in
}

// Validate 는 저장해도 되는 값인지 확인한다. Normalized 를 거친 값에 쓴다.
func (in TaskInput) Validate() error {
	if in.Title == "" {
		return errors.New("제목이 비어 있습니다")
	}
	if !in.Kind.Valid() {
		return fmt.Errorf("알 수 없는 종류: %q", in.Kind)
	}
	if !in.Priority.Valid() {
		return fmt.Errorf("알 수 없는 우선순위: %d", in.Priority)
	}
	if err := ValidateRange(in.Start, in.Due); err != nil {
		return err
	}
	if in.Kind == KindEvent && in.Start == "" {
		return errors.New("일정에는 날짜가 필요합니다")
	}
	if in.Time != "" {
		if _, err := time.Parse("15:04", in.Time); err != nil {
			return fmt.Errorf("시각 형식이 잘못되었습니다: %q", in.Time)
		}
	}
	return nil
}

func (k Kind) Valid() bool { return k == KindTask || k == KindEvent }

func (s Status) Valid() bool {
	return s == StatusTodo || s == StatusDoing || s == StatusHold || s == StatusDone
}

func (p Priority) Valid() bool { return p >= PriorityHigh && p <= PriorityLow }

func (r Repeat) Valid() bool {
	return r == RepeatNone || r == RepeatDaily || r == RepeatWeekly || r == RepeatMonthly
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
