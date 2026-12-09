package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"posil-calendar/internal/domain"
)

// 실제 SQLite 파일에 대해 테스트한다 (임시 폴더).
func open(t *testing.T) (*Store, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "data", "work.db")
	s, err := Open(file)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, file
}

func TestOpenIsRepeatable(t *testing.T) {
	s, file := open(t)
	ctx := context.Background()
	if _, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "남는 업무"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	s.Close()

	// 다시 열어도 스키마를 또 만들려다 실패하지 않고, 데이터가 그대로 있어야 한다.
	again, err := Open(file)
	if err != nil {
		t.Fatalf("다시 열기: %v", err)
	}
	defer again.Close()
	tasks, err := again.ListTasks(ctx)
	if err != nil || len(tasks) != 1 || tasks[0].Title != "남는 업무" {
		t.Fatalf("다시 연 뒤 목록 = %+v, %v", tasks, err)
	}
}

func TestCreateAndListTasks(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	buy, _, err := s.EnsureChip(ctx, "구매", 250)
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := s.EnsureChip(ctx, "문서", 150)
	if err != nil {
		t.Fatal(err)
	}

	created, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindTask, Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08", Time: "14:30", DueTime: "18:00",
		Important: true, ChipIDs: []int64{doc.ID, buy.ID},
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != domain.StatusTodo || created.DoneAt != "" || created.Start != "2026-12-03" || created.Time != "14:30" || created.DueTime != "18:00" {
		t.Fatalf("만든 업무 = %+v", created)
	}
	// 칩은 붙인 순서를 지킨다.
	if len(created.ChipIDs) != 2 || created.ChipIDs[0] != doc.ID || created.ChipIDs[1] != buy.ID {
		t.Fatalf("칩 순서 = %v", created.ChipIDs)
	}

	undated, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "날짜 미정"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if undated.Start != "" || undated.Due != "" {
		t.Fatalf("날짜 미정은 빈 글자여야 한다: %+v", undated)
	}
	// 빈 목록도 null 이 아니라 빈 배열로 나가야 화면에서 바로 쓸 수 있다.
	if undated.ChipIDs == nil || undated.Checks == nil || undated.Logs == nil {
		t.Fatalf("딸린 목록이 nil 이다: %+v", undated)
	}

	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("목록 = %d건, %v", len(tasks), err)
	}
	if _, err := s.GetTask(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 업무 조회 = %v", err)
	}
}

func TestSchemaRejectsBadRows(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	bad := []domain.TaskInput{
		{Kind: domain.KindTask, Title: "거꾸로", Start: "2026-12-09", Due: "2026-12-08"},
		{Kind: domain.KindTask, Title: "한쪽만", Start: "2026-12-09"},
		{Kind: domain.KindTask, Title: "없는 칩", ChipIDs: []int64{12345}},
	}
	for _, in := range bad {
		if _, err := s.CreateTask(ctx, in, time.Now()); err == nil {
			t.Errorf("DB 가 %q 를 받아들였다", in.Title)
		}
	}
	// 실패한 저장은 흔적을 남기지 않는다 (업무만 들어가고 칩 연결이 빠지는 일이 없어야 한다).
	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 0 {
		t.Fatalf("실패한 저장이 남았다: %+v, %v", tasks, err)
	}
}

func TestEnsureChipIgnoresSpacingAndCase(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	first, created, err := s.EnsureChip(ctx, "기획 회의", 295)
	if err != nil || !created {
		t.Fatalf("첫 칩 = %+v, %v, %v", first, created, err)
	}
	same, created, err := s.EnsureChip(ctx, "기획회의", 10)
	if err != nil || created || same.ID != first.ID || same.Hue != 295 {
		t.Fatalf("같은 이름은 기존 칩을 돌려줘야 한다: %+v, %v, %v", same, created, err)
	}
	chips, err := s.ListChips(ctx)
	if err != nil || len(chips) != 1 {
		t.Fatalf("칩 목록 = %+v, %v", chips, err)
	}
	if err := s.SetChipHue(ctx, first.ID, 150); err != nil {
		t.Fatal(err)
	}
	if chips, _ := s.ListChips(ctx); chips[0].Hue != 150 {
		t.Fatalf("색을 바꾼 칩 = %+v", chips[0])
	}
	if err := s.SetChipHue(ctx, first.ID+99, 150); err == nil {
		t.Fatal("없는 칩의 색 바꾸기는 실패해야 한다")
	}
}

func TestSettings(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	if v, err := s.GetSetting(ctx, "hotkey", "Ctrl+Alt+Space"); err != nil || v != "Ctrl+Alt+Space" {
		t.Fatalf("기본값 = %q, %v", v, err)
	}
	if err := s.SetSetting(ctx, "hotkey", "Ctrl+Shift+K"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, "hotkey", "Ctrl+Alt+N"); err != nil {
		t.Fatal(err)
	}
	if v, err := s.GetSetting(ctx, "hotkey", ""); err != nil || v != "Ctrl+Alt+N" {
		t.Fatalf("덮어쓴 값 = %q, %v", v, err)
	}
}

func TestDuplicateTask(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	buy, _, _ := s.EnsureChip(ctx, "구매", 250)
	task, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindEvent, Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08",
		Important: true, ChipIDs: []int64{buy.ID},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	task.Status, task.DoneAt, task.HoldReason, task.Repeat = domain.StatusDone, "2026-12-04", "회신 대기", domain.RepeatWeekly
	if err := s.UpdateTask(ctx, task, "상태 대기 → 완료", now); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"금액표", "비교표"} {
		if err := s.AddCheck(ctx, task.ID, text); err != nil {
			t.Fatal(err)
		}
	}
	original, _ := s.GetTask(ctx, task.ID)
	if err := s.SetCheckDone(ctx, original.Checks[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.AddLog(ctx, task.ID, "두 곳 견적 받음", now); err != nil {
		t.Fatal(err)
	}

	got, err := s.DuplicateTask(ctx, task.ID, now.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == task.ID || got.Kind != domain.KindEvent || got.Title != "견적 비교" || got.Start != "2026-12-03" || got.Due != "2026-12-08" || !got.Important {
		t.Fatalf("사본 = %+v", got)
	}
	// 상태 · 반복은 옮기지 않는다.
	if got.Status != domain.StatusTodo || got.DoneAt != "" || got.HoldReason != "" || got.Repeat != domain.RepeatNone {
		t.Fatalf("사본의 상태 = %+v", got)
	}
	if len(got.ChipIDs) != 1 || got.ChipIDs[0] != buy.ID {
		t.Fatalf("칩 = %v", got.ChipIDs)
	}
	if len(got.Checks) != 2 || got.Checks[0].Text != "금액표" || !got.Checks[0].Done || got.Checks[1].Done {
		t.Fatalf("체크리스트 = %+v", got.Checks)
	}
	// 사용자가 적은 메모만 원래 날짜로 옮긴다. 자동 기록은 원본의 이력이다.
	if len(got.Logs) != 1 || got.Logs[0].Text != "두 곳 견적 받음" || got.Logs[0].Auto || got.Logs[0].Date != "2026-12-04" {
		t.Fatalf("메모 = %+v", got.Logs)
	}
	// 원본은 그대로다.
	after, _ := s.GetTask(ctx, task.ID)
	if after.Status != domain.StatusDone || len(after.Checks) != 2 || len(after.Logs) != 2 {
		t.Fatalf("원본 = %+v", after)
	}
	if _, err := s.DuplicateTask(ctx, 999, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 업무 = %v", err)
	}
}

func TestUpdateAndDeleteTask(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	buy, _, _ := s.EnsureChip(ctx, "구매", 250)
	doc, _, _ := s.EnsureChip(ctx, "문서", 150)
	task, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindTask, Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08",
		ChipIDs: []int64{buy.ID},
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	task.Title, task.Start, task.Due = "금액표 갱신", "", ""
	task.Status, task.DoneAt, task.HoldReason = domain.StatusDone, "2026-12-04", "회신 대기"
	task.ChipIDs = []int64{doc.ID, buy.ID}
	if err := s.UpdateTask(ctx, task, "상태 대기 → 완료", now); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "금액표 갱신" || got.Start != "" || got.Status != domain.StatusDone || got.DoneAt != "2026-12-04" || got.HoldReason != "회신 대기" {
		t.Fatalf("고친 업무 = %+v", got)
	}
	if len(got.ChipIDs) != 2 || got.ChipIDs[0] != doc.ID {
		t.Fatalf("칩 = %v", got.ChipIDs)
	}
	if len(got.Logs) != 1 || !got.Logs[0].Auto || got.Logs[0].Date != "2026-12-04" {
		t.Fatalf("자동 기록 = %+v", got.Logs)
	}

	// 없는 칩을 붙이려는 수정은 통째로 되돌려진다.
	broken := got
	broken.Title, broken.ChipIDs = "깨진 수정", []int64{999}
	if err := s.UpdateTask(ctx, broken, "", now); err == nil {
		t.Fatal("없는 칩을 받아들였다")
	}
	if after, _ := s.GetTask(ctx, task.ID); after.Title != "금액표 갱신" || len(after.ChipIDs) != 2 {
		t.Fatalf("실패한 수정이 남았다: %+v", after)
	}
	if err := s.UpdateTask(ctx, domain.Task{ID: 999, Title: "x", Status: domain.StatusTodo}, "", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 업무 수정 = %v", err)
	}

	// 칩을 지우면 업무에서 칩만 떨어진다.
	if err := s.DeleteChip(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	if after, _ := s.GetTask(ctx, task.ID); len(after.ChipIDs) != 1 || after.ChipIDs[0] != buy.ID {
		t.Fatalf("칩 삭제 뒤 = %v", after.ChipIDs)
	}

	if err := s.DeleteTask(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTask(ctx, task.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("두 번 지우기 = %v", err)
	}
	// 딸린 줄도 함께 지워져야 한다.
	var left int
	if err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM logs) + (SELECT COUNT(*) FROM task_chips)`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("딸린 줄이 남았다: %d, %v", left, err)
	}
}

func TestChecksAndLogs(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	task, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "설계서 갱신"}, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"초안", "검토"} {
		if err := s.AddCheck(ctx, task.ID, text); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddLog(ctx, task.ID, "초안 작성", now); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetTask(ctx, task.ID)
	if len(got.Checks) != 2 || got.Checks[0].Text != "초안" || got.Checks[1].Done {
		t.Fatalf("체크리스트 = %+v", got.Checks)
	}
	if len(got.Logs) != 1 || got.Logs[0].Auto || got.Logs[0].Date != "2026-12-04" {
		t.Fatalf("메모 = %+v", got.Logs)
	}

	if err := s.SetCheckDone(ctx, got.Checks[1].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCheck(ctx, got.Checks[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteLog(ctx, got.Logs[0].ID); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetTask(ctx, task.ID)
	if len(got.Checks) != 1 || !got.Checks[0].Done || len(got.Logs) != 0 {
		t.Fatalf("고친 뒤 = %+v / %+v", got.Checks, got.Logs)
	}

	// 없는 대상은 조용히 넘어가지 않는다.
	if err := s.AddCheck(ctx, 999, "x"); err == nil {
		t.Fatal("없는 업무에 단계를 달았다")
	}
	if err := s.SetCheckDone(ctx, 999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 단계 = %v", err)
	}
	if err := s.DeleteLog(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("없는 메모 = %v", err)
	}
}

func TestSeries(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	doc, _, _ := s.EnsureChip(ctx, "문서", 150)
	first, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindTask, Title: "주간보고 작성", Start: "2026-12-04", Due: "2026-12-04", ChipIDs: []int64{doc.ID},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddCheck(ctx, first.ID, "초안"); err != nil {
		t.Fatal(err)
	}
	first, _ = s.GetTask(ctx, first.ID)
	first.Repeat, first.Status = domain.RepeatWeekly, domain.StatusDoing
	if err := s.UpdateTask(ctx, first, "", now); err != nil {
		t.Fatal(err)
	}

	// 반복을 켠 줄은 첫 날짜의 예외 건이 되고(진행 상태 그대로), 같은 내용의 원본이 새로 생긴다.
	if err := s.StartSeries(ctx, first.ID, now); err != nil {
		t.Fatal(err)
	}
	tasks, _ := s.ListTasks(ctx)
	if len(tasks) != 2 {
		t.Fatalf("업무 %d건", len(tasks))
	}
	exception, series := tasks[0], tasks[1]
	if exception.SeriesID != series.ID || exception.SeriesDate != "2026-12-04" || exception.Repeat != domain.RepeatNone || exception.Status != domain.StatusDoing {
		t.Fatalf("첫 날짜 = %+v", exception)
	}
	if !series.IsSeries() || series.Status != domain.StatusTodo || len(series.ChipIDs) != 1 || len(series.Checks) != 1 || series.Checks[0].Done {
		t.Fatalf("원본 = %+v", series)
	}

	// 반복 날짜의 예외 건은 한 날짜에 하나뿐이다.
	id, err := s.CreateException(ctx, series.ID, "2026-12-11", "2026-12-11", now)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := s.CreateException(ctx, series.ID, "2026-12-11", "2026-12-11", now); err != nil || again != id {
		t.Fatalf("두 번째 = %d, %v (처음 %d)", again, err, id)
	}
	second, _ := s.GetTask(ctx, id)
	if second.Start != "2026-12-11" || second.SeriesID != series.ID || len(second.ChipIDs) != 1 || len(second.Checks) != 1 {
		t.Fatalf("예외 건 = %+v", second)
	}

	// 이 날만 지우기: 지운 날짜로 남고 예외 건은 사라진다.
	if err := s.SkipOccurrence(ctx, series.ID, "2026-12-11", id); err != nil {
		t.Fatal(err)
	}
	if series, _ = s.GetTask(ctx, series.ID); len(series.Skips) != 1 || series.Skips[0] != "2026-12-11" {
		t.Fatalf("지운 날짜 = %v", series.Skips)
	}
	if _, err := s.GetTask(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("지운 예외 건 = %v", err)
	}

	// 반복 끄기(keep): 그 날 앞날까지로 줄이고 뒤쪽 예외 건은 평범한 업무로 남긴다.
	later, _ := s.CreateException(ctx, series.ID, "2026-12-25", "2026-12-25", now)
	if err := s.CutSeries(ctx, series.ID, "2026-12-18", true, now); err != nil {
		t.Fatal(err)
	}
	series, _ = s.GetTask(ctx, series.ID)
	if kept, _ := s.GetTask(ctx, later); series.RepeatUntil != "2026-12-17" || kept.SeriesID != 0 || kept.SeriesDate != "" {
		t.Fatalf("끊은 원본 = %q, 남긴 건 = %+v", series.RepeatUntil, kept)
	}
	// 이 날부터 지우기를 첫 날짜에 하면 원본이 지워지고, 앞쪽 예외 건이 없으니 모두 사라진다.
	if err := s.CutSeries(ctx, series.ID, "2026-12-04", false, now); err != nil {
		t.Fatal(err)
	}
	if tasks, _ = s.ListTasks(ctx); len(tasks) != 1 || tasks[0].ID != later {
		t.Fatalf("남은 업무 = %+v", tasks)
	}
}

func TestDeleteSeries(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	task, _ := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindEvent, Title: "팀 회의", Start: "2026-12-07", Due: "2026-12-07"}, now)
	task.Repeat = domain.RepeatWeekly
	if err := s.UpdateTask(ctx, task, "", now); err != nil {
		t.Fatal(err)
	}
	if err := s.StartSeries(ctx, task.ID, now); err != nil {
		t.Fatal(err)
	}
	task, _ = s.GetTask(ctx, task.ID)
	if _, err := s.CreateException(ctx, task.SeriesID, "2026-12-14", "2026-12-14", now); err != nil {
		t.Fatal(err)
	}
	other, _ := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "다른 업무"}, now)
	if err := s.DeleteSeries(ctx, task.SeriesID); err != nil {
		t.Fatal(err)
	}
	if tasks, _ := s.ListTasks(ctx); len(tasks) != 1 || tasks[0].ID != other.ID {
		t.Fatalf("남은 업무 = %+v", tasks)
	}
}

func TestBackupAndRestore(t *testing.T) {
	s, file := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 1, 18, 0, 0, 0, time.Local)
	chip, _, _ := s.EnsureChip(ctx, "구매", 250)
	kept, err := s.CreateTask(ctx, domain.TaskInput{
		Kind: domain.KindTask, Title: "견적 비교", Start: "2026-12-03", Due: "2026-12-08",
		Important: true, ChipIDs: []int64{chip.ID},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddCheck(ctx, kept.ID, "금액표"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddLog(ctx, kept.ID, "두 곳 견적 받음", now); err != nil {
		t.Fatal(err)
	}

	backup := filepath.Join(filepath.Dir(file), "backup", "work_261201_1800.db")
	if err := s.BackupTo(ctx, backup); err != nil {
		t.Fatal(err)
	}
	if err := s.BackupTo(ctx, backup); err == nil {
		t.Fatal("같은 이름의 백업을 덮어쓰면 안 된다")
	}

	// 백업 뒤에 데이터를 바꾸고 설정도 바꾼다.
	if err := s.DeleteTask(ctx, kept.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "백업 뒤에 만든 업무"}, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.EnsureChip(ctx, "문서", 150); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, "settings", "지금 설정"); err != nil {
		t.Fatal(err)
	}

	if err := s.RestoreFrom(ctx, backup); err != nil {
		t.Fatal(err)
	}
	tasks, _ := s.ListTasks(ctx)
	chips, _ := s.ListChips(ctx)
	if len(tasks) != 1 || tasks[0].Title != "견적 비교" || len(tasks[0].ChipIDs) != 1 || len(tasks[0].Checks) != 1 || len(tasks[0].Logs) != 1 {
		t.Fatalf("복원한 업무 = %+v", tasks)
	}
	if len(chips) != 1 || chips[0].Name != "구매" {
		t.Fatalf("복원한 칩 = %+v", chips)
	}
	// 설정은 복원 대상이 아니다.
	if v, _ := s.GetSetting(ctx, "settings", ""); v != "지금 설정" {
		t.Fatalf("설정이 바뀌었다: %q", v)
	}
	// 복원에 쓴 임시 파일은 남기지 않는다.
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(file), "restore-*")); len(left) != 0 {
		t.Fatalf("임시 파일이 남았다: %v", left)
	}
	// 복원한 뒤에도 평소처럼 쓸 수 있어야 한다.
	if _, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "복원 뒤 업무"}, now); err != nil {
		t.Fatal(err)
	}

	// 이 프로그램의 백업이 아닌 파일은 거절하고, 지금 데이터는 그대로 둔다.
	garbage := filepath.Join(t.TempDir(), "garbage.db")
	if err := os.WriteFile(garbage, []byte("이건 데이터 파일이 아닙니다"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(t.TempDir(), "empty.db")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{garbage, empty, filepath.Join(t.TempDir(), "없는 파일.db")} {
		if err := s.RestoreFrom(ctx, bad); err == nil {
			t.Errorf("%s 를 받아들였다", filepath.Base(bad))
		}
	}
	if tasks, _ := s.ListTasks(ctx); len(tasks) != 2 {
		t.Fatalf("거절한 복원이 데이터를 바꿨다: %d건", len(tasks))
	}
}

func TestInTxRollsBackEverything(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Now()
	task, err := s.CreateTask(ctx, domain.TaskInput{Kind: domain.KindTask, Title: "원래 제목"}, now)
	if err != nil {
		t.Fatal(err)
	}

	// 안에서 쓴 것(바깥 트랜잭션을 여는 메서드 포함)은 오류가 나면 모두 되돌린다.
	failed := errors.New("중간 실패")
	err = s.InTx(ctx, func(st *Store) error {
		changed := task
		changed.Title = "바뀐 제목"
		if err := st.UpdateTask(ctx, changed, "", now); err != nil {
			return err
		}
		if _, err := st.DuplicateTask(ctx, task.ID, now); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("InTx 오류 = %v", err)
	}
	tasks, err := s.ListTasks(ctx)
	if err != nil || len(tasks) != 1 || tasks[0].Title != "원래 제목" {
		t.Fatalf("되돌린 뒤 목록 = %+v, %v", tasks, err)
	}

	// 성공하면 모두 남는다.
	if err := s.InTx(ctx, func(st *Store) error {
		_, err := st.DuplicateTask(ctx, task.ID, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if tasks, _ := s.ListTasks(ctx); len(tasks) != 2 {
		t.Fatalf("커밋 뒤 업무 수 = %d", len(tasks))
	}
}
