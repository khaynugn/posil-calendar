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
		{"알 수 없는 종류", TaskInput{Title: "a", Kind: "memo"}, true},
		{"날짜 없는 일정", TaskInput{Title: "회의", Kind: KindEvent}, true},
		{"시각 있는 일정", TaskInput{Title: "회의", Kind: KindEvent, Start: "2026-12-02", Time: "14:00"}, false},
		{"잘못된 시각", TaskInput{Title: "회의", Kind: KindEvent, Start: "2026-12-02", Time: "25:00"}, true},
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
	if in.Title != "a" || in.Start != "2026-12-04" || in.Kind != KindTask || in.Priority != PriorityNormal {
		t.Fatalf("기본값 채우기 실패: %+v", in)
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
