package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"work-planner/internal/domain"
	"work-planner/internal/store"
)

// ExportService 는 데이터를 다른 프로그램에서 볼 수 있는 파일로 내보내는 API 다.
type ExportService struct {
	store  *store.Store
	system System
	now    func() time.Time
}

func NewExportService(st *store.Store, system System) *ExportService {
	return &ExportService{store: st, system: system, now: time.Now}
}

// ExportTasks 는 모든 업무 · 일정을 파일로 내보낸다. format 은 "csv" 또는 "json" 이다.
// 저장할 곳은 사용자가 고르고, 취소하면 false 를 돌려준다.
func (e *ExportService) ExportTasks(ctx context.Context, format string) (bool, error) {
	tasks, err := e.store.ListTasks(ctx)
	if err != nil {
		return false, err
	}
	chips, err := e.store.ListChips(ctx)
	if err != nil {
		return false, err
	}
	var body []byte
	var filter FileFilter
	switch format {
	case "csv":
		body, err = tasksCSV(tasks, chips)
		filter = FileFilter{Name: "CSV (엑셀에서 열림)", Pattern: "*.csv"}
	case "json":
		body, err = json.MarshalIndent(struct {
			ExportedAt string        `json:"exportedAt"`
			Chips      []domain.Chip `json:"chips"`
			Tasks      []domain.Task `json:"tasks"`
		}{e.now().Format(time.RFC3339), chips, tasks}, "", "  ")
		filter = FileFilter{Name: "JSON", Pattern: "*.json"}
	default:
		return false, fmt.Errorf("알 수 없는 형식: %q", format)
	}
	if err != nil {
		return false, fmt.Errorf("내보낼 내용 만들기: %w", err)
	}
	return e.save("내보내기", "업무_"+e.now().Format("060102")+"."+format, filter, body)
}

// SaveText 는 글(업무 보고)을 파일로 저장한다. name 은 처음에 제안할 파일 이름이다.
func (e *ExportService) SaveText(ctx context.Context, name, text string) (bool, error) {
	filter := FileFilter{Name: "글 파일", Pattern: "*.txt;*.md"}
	// 메모장이 한글을 바르게 읽도록 줄바꿈을 Windows 방식으로 맞춘다.
	body := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	return e.save("파일로 저장", name, filter, []byte(body))
}

func (e *ExportService) save(title, name string, filter FileFilter, body []byte) (bool, error) {
	file, ok, err := e.system.PickSaveFile(title, name, filter)
	if err != nil || !ok {
		return false, err
	}
	if err := os.WriteFile(file, body, 0o644); err != nil {
		return false, fmt.Errorf("파일 저장: %w", err)
	}
	return true, nil
}

var kindLabel = map[domain.Kind]string{domain.KindTask: "업무", domain.KindEvent: "일정"}
var priorityLabel = map[domain.Priority]string{domain.PriorityHigh: "높음", domain.PriorityNormal: "보통", domain.PriorityLow: "낮음"}
var repeatLabel = map[domain.Repeat]string{domain.RepeatDaily: "매일", domain.RepeatWeekly: "매주", domain.RepeatMonthly: "매월", domain.RepeatYearly: "매년"}

// tasksCSV 는 업무 한 건을 한 줄로 만든다. 엑셀이 한글을 바르게 읽도록 맨 앞에 BOM 을 붙인다.
func tasksCSV(tasks []domain.Task, chips []domain.Chip) ([]byte, error) {
	chipName := make(map[int64]string, len(chips))
	for _, c := range chips {
		chipName[c.ID] = c.Name
	}
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	rows := [][]string{{"종류", "제목", "시작일", "마감일", "시각", "상태", "우선순위", "칩", "멈춘 사유", "반복", "완료일", "체크리스트", "메모"}}
	for _, t := range tasks {
		status, priority := "", ""
		if t.Kind == domain.KindTask { // 일정에는 상태 · 우선순위가 없다
			status, priority = t.Status.Label(), priorityLabel[t.Priority]
		}
		names := make([]string, 0, len(t.ChipIDs))
		for _, id := range t.ChipIDs {
			names = append(names, chipName[id])
		}
		done := 0
		for _, c := range t.Checks {
			if c.Done {
				done++
			}
		}
		checks := ""
		if len(t.Checks) > 0 {
			checks = fmt.Sprintf("%d/%d", done, len(t.Checks))
		}
		var notes []string
		for _, l := range t.Logs {
			if !l.Auto {
				notes = append(notes, l.Date+" "+l.Text)
			}
		}
		rows = append(rows, []string{
			kindLabel[t.Kind], t.Title, t.Start, t.Due, t.Time, status, priority,
			strings.Join(names, ", "), t.HoldReason, repeatLabel[t.Repeat], t.DoneAt, checks, strings.Join(notes, "\n"),
		})
	}
	if err := w.WriteAll(rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
