package domain

import "testing"

func TestTaskInputNormalizedAndValidate(t *testing.T) {
	cases := []struct {
		name    string
		in      TaskInput
		wantErr bool
	}{
		{"날짜 없는 업무", TaskInput{Title: "  견적 비교  "}, false},
		{"하루짜리: 마감만 주면 시작도 같은 날", TaskInput{Title: "a", Due: "2026-12-04"}, false},
		{"기간", TaskInput{Title: "a", Start: "2026-12-03", Due: "2026-12-08", Priority: PriorityHigh}, false},
		{"제목 없음", TaskInput{Title: "   "}, true},
		{"시작이 마감보다 늦음", TaskInput{Title: "a", Start: "2026-12-09", Due: "2026-12-08"}, true},
		{"없는 날짜", TaskInput{Title: "a", Start: "2026-02-30", Due: "2026-03-01"}, true},
		{"범위 밖 우선순위", TaskInput{Title: "a", Priority: 7}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := c.in.Normalized()
			if err := in.Validate(); (err != nil) != c.wantErr {
				t.Fatalf("Validate() = %v, 오류 기대 %v", err, c.wantErr)
			}
		})
	}

	in := TaskInput{Title: "  a ", Due: "2026-12-04"}.Normalized()
	if in.Title != "a" || in.Start != "2026-12-04" || in.Priority != PriorityNormal {
		t.Fatalf("기본값 채우기 실패: %+v", in)
	}
	// 하루짜리에서 종료 시각이 시작 시각보다 이르면 종료 시각을 지운다. 같거나 늦으면 그대로다.
	if got := (TaskInput{Title: "a", Start: "2026-12-04", Time: "08:00", DueTime: "07:00"}).Normalized(); got.DueTime != "" {
		t.Fatalf("하루짜리 거꾸로 된 종료 시각이 남았다: %+v", got)
	}
	if got := (TaskInput{Title: "a", Start: "2026-12-04", Time: "08:00", DueTime: "08:00"}).Normalized(); got.DueTime != "08:00" {
		t.Fatalf("시작과 같은 종료 시각이 지워졌다: %+v", got)
	}
}

func TestChipKey(t *testing.T) {
	if ChipKey("기획 회의") != ChipKey("기획회의") || ChipKey("ACME") != ChipKey(" acme ") {
		t.Fatal("띄어쓰기 · 대소문자를 무시해야 한다")
	}
	if err := ValidateChip("  ", 10); err == nil {
		t.Fatal("빈 이름은 거절해야 한다")
	}
	if err := ValidateChip("구매", 360); err == nil {
		t.Fatal("범위 밖 색은 거절해야 한다")
	}
}

func ptr[T any](v T) *T { return &v }

func TestApplyPatch(t *testing.T) {
	const today = "2026-12-04"
	base := Task{Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08", Status: StatusTodo, Priority: PriorityNormal, ChipIDs: []int64{1}}

	// 완료로 바꾸면 완료일과 기록 글이 생기고, 다시 풀면 완료일이 지워진다.
	done, log, err := base.Apply(TaskPatch{Status: ptr(StatusDone)}, today)
	if err != nil || done.DoneAt != today || log != "상태 대기 → 완료" {
		t.Fatalf("완료 = %+v, %q, %v", done, log, err)
	}
	back, log, err := done.Apply(TaskPatch{Status: ptr(StatusDoing)}, today)
	if err != nil || back.DoneAt != "" || log != "상태 완료 → 진행중" {
		t.Fatalf("되돌리기 = %+v, %q, %v", back, log, err)
	}
	// 같은 상태를 다시 보내면 아무 일도 없다.
	if same, log, err := done.Apply(TaskPatch{Status: ptr(StatusDone)}, "2026-12-09"); err != nil || log != "" || same.DoneAt != today {
		t.Fatalf("같은 상태 = %+v, %q, %v", same, log, err)
	}

	// 시작 · 마감 시각은 "HH:MM" 만 받고, 날짜 미정이 되면 함께 지워진다.
	timed, _, err := base.Apply(TaskPatch{Time: ptr("09:30"), DueTime: ptr("18:00")}, today)
	if err != nil || timed.Time != "09:30" || timed.DueTime != "18:00" {
		t.Fatalf("시각 = %+v, %v", timed, err)
	}
	if _, _, err := base.Apply(TaskPatch{Time: ptr("9:30")}, today); err == nil {
		t.Fatal("잘못된 시각을 받았다")
	}
	if _, _, err := base.Apply(TaskPatch{DueTime: ptr("24:00")}, today); err == nil {
		t.Fatal("잘못된 마감 시각을 받았다")
	}
	if undated, _, _ := timed.Apply(TaskPatch{Start: ptr(""), Due: ptr("")}, today); undated.Time != "" || undated.DueTime != "" {
		t.Fatalf("날짜 미정인데 시각이 남았다: %q %q", undated.Time, undated.DueTime)
	}
	if cleared, _, _ := timed.Apply(TaskPatch{DueTime: ptr("")}, today); cleared.DueTime != "" || cleared.Time != "09:30" {
		t.Fatalf("마감 시각만 지우기 = %+v", cleared)
	}
	// 기간 20:00 ~ 09:05 를 하루짜리로 줄이면 거절하지 않고 종료 시각만 지운다. 기간일 때는 마감 시각이 시작 시각보다 일러도 된다.
	overnight, _, err := base.Apply(TaskPatch{Time: ptr("20:00"), DueTime: ptr("09:05")}, today)
	if err != nil || overnight.DueTime != "09:05" {
		t.Fatalf("기간 시각 = %+v, %v", overnight, err)
	}
	if oneDay, _, err := overnight.Apply(TaskPatch{Start: ptr("2026-12-03"), Due: ptr("2026-12-03")}, today); err != nil || oneDay.Time != "20:00" || oneDay.DueTime != "" {
		t.Fatalf("하루로 줄이기 = %+v, %v", oneDay, err)
	}

	// 보내지 않은 항목은 그대로다.
	renamed, _, err := base.Apply(TaskPatch{Title: ptr("  금액표 갱신 ")}, today)
	if err != nil || renamed.Title != "금액표 갱신" || renamed.Start != base.Start || len(renamed.ChipIDs) != 1 {
		t.Fatalf("제목만 = %+v, %v", renamed, err)
	}
	// 날짜 미정으로 보내기, 칩 모두 떼기(겹친 번호는 한 번만)
	undated, _, err := base.Apply(TaskPatch{Start: ptr(""), Due: ptr(""), ChipIDs: []int64{}}, today)
	if err != nil || undated.Start != "" || undated.Due != "" || len(undated.ChipIDs) != 0 {
		t.Fatalf("날짜 미정 = %+v, %v", undated, err)
	}
	if chips, _, _ := base.Apply(TaskPatch{ChipIDs: []int64{3, 1, 3}}, today); len(chips.ChipIDs) != 2 || chips.ChipIDs[0] != 3 {
		t.Fatalf("칩 = %v", chips.ChipIDs)
	}

	// 일정으로 바꾸면 끝낸 표시 · 멈춘 사유가 지워지고, 다시 업무로 돌려도 대기에서 시작한다.
	doneTask, _, _ := base.Apply(TaskPatch{Status: ptr(StatusDone)}, today)
	event, _, err := doneTask.Apply(TaskPatch{Kind: ptr(KindEvent)}, today)
	if err != nil || event.Kind != KindEvent || event.Status != StatusTodo || event.DoneAt != "" {
		t.Fatalf("일정으로 바꿈 = %+v, %v", event, err)
	}
	if back, _, err := event.Apply(TaskPatch{Kind: ptr(KindTask), Status: ptr(StatusDoing)}, today); err != nil || back.Status != StatusDoing {
		t.Fatalf("업무로 되돌리며 상태 바꿈 = %+v, %v", back, err)
	}

	bad := []struct {
		name string
		task Task
		p    TaskPatch
	}{
		{"빈 제목", base, TaskPatch{Title: ptr("  ")}},
		{"거꾸로 된 기간", base, TaskPatch{Due: ptr("2026-12-01")}},
		{"한쪽 날짜만 비움", base, TaskPatch{Start: ptr("")}},
		{"범위 밖 우선순위", base, TaskPatch{Priority: ptr(Priority(9))}},
		{"알 수 없는 상태", base, TaskPatch{Status: ptr(Status("later"))}},
		{"알 수 없는 종류", base, TaskPatch{Kind: ptr(Kind("memo"))}},
		{"일정의 상태", event, TaskPatch{Status: ptr(StatusDone)}},
	}
	for _, c := range bad {
		if _, _, err := c.task.Apply(c.p, today); err == nil {
			t.Errorf("%s: 거절해야 한다", c.name)
		}
	}
}
