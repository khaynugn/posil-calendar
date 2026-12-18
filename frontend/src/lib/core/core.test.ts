import { describe, expect, it } from "vitest";
import { dow, monthWeeks, weekStart, weekdayOrder } from "./dates";
import { offDayChecker } from "./holidays";
import { calendarOrder, foldedCount, isActiveOn, laneOrder, layoutWeek, type Span } from "./layout";
import { parseQuick, pickQuickDate, quickSchedule, stripDates } from "./parseQuick";

const T = "2026-12-01"; // 화요일
const span = (id: number, start: string, due: string): Span => ({ id, start, due });

describe("parseQuick", () => {
  const q = (s: string) => parseQuick(s, T, 0);

  it("날짜와 제목을 한 줄에서 나눈다", () => {
    expect(q("금요일까지 견적 비교")).toMatchObject({ title: "견적 비교", start: "2026-12-04", due: "2026-12-04" });
  });
  it("기간을 읽는다", () => {
    expect(q("12/8~12/10 VM 테스트")).toMatchObject({ title: "VM 테스트", start: "2026-12-08", due: "2026-12-10" });
    expect(q("내일 3일간 가이드 보완")).toMatchObject({ title: "가이드 보완", start: "2026-12-02", due: "2026-12-04" });
    expect(q("12월 24일부터 12월 26일까지 휴가").due).toBe("2026-12-26");
  });
  it("요일은 오늘을 포함해 가장 가까운 날로 본다", () => {
    expect(q("화요일 점검").start).toBe(T);
    expect(q("다음주 수요일 회의").start).toBe("2026-12-09");
  });
  it("반년 넘게 지난 날짜는 내년으로 본다", () => {
    expect(q("1/5 신년 계획").start).toBe("2027-01-05");
  });
  it("날짜처럼 보이는 낱말을 날짜로 오해하지 않는다", () => {
    expect(q("오늘의집 견적 확인")).toEqual({ title: "오늘의집 견적 확인", start: "", due: "", tokens: [] });
    expect(q("메모리 1.5배 증설 검토").start).toBe("");
    expect(q("   ").title).toBe("");
  });
  it("'다음주' 는 주 시작 요일 설정을 따른다", () => {
    const sunday = "2026-12-06";
    expect(parseQuick("다음주 수요일 회의", sunday, 0).start).toBe("2026-12-16"); // 일요일 시작: 일요일은 새 주의 첫날
    expect(parseQuick("다음주 수요일 회의", sunday, 1).start).toBe("2026-12-09"); // 월요일 시작: 일요일은 그 주의 마지막 날
  });
  it("시각 · 우선순위 · 칩은 읽지 않고 제목에 그대로 둔다", () => {
    expect(q("내일 14:00 주간 회의")).toMatchObject({ title: "14:00 주간 회의", start: "2026-12-02" });
    expect(q("3시 방향 점검").title).toBe("3시 방향 점검");
    expect(q("C# 정리 !중요 #팀")).toEqual({ title: "C# 정리 !중요 #팀", start: "", due: "", tokens: [] });
  });
  it("날짜로 읽은 말의 자리를 글에 나온 순서로 알려 준다", () => {
    const text = "견적 비교 금요일까지";
    expect(q(text).tokens.map((t) => text.slice(t.from, t.to))).toEqual(["금요일까지"]);
    const range = "12/8~12/10  3일간 VM";
    expect(q(range).tokens.map((t) => range.slice(t.from, t.to))).toEqual(["12/8", "12/10", "3일간"]);
  });
});

describe("stripDates", () => {
  const strip = (s: string) => stripDates(s, T, 0);

  it("날짜로 읽은 말만 글에서 지운다", () => {
    expect(strip("내일 주간 회의 !높음 #팀")).toBe("주간 회의 !높음 #팀");
  });
  it("기간을 지우면 사이의 물결표도 함께 지운다", () => {
    expect(strip("12/8~12/10 VM 테스트")).toBe("VM 테스트");
    expect(strip("VM 테스트 12/8 ~ 12/10")).toBe("VM 테스트");
  });
  it("지운 자리가 이어져 새로 읽히는 말도 지운다", () => {
    expect(strip("12월 내일 5일 회의")).toBe("회의");
  });
  it("날짜로 읽은 말이 없으면 글을 그대로 둔다", () => {
    expect(strip("주간  회의 ")).toBe("주간  회의 ");
  });
});

describe("주 계산", () => {
  it("주 시작 요일에 따라 주의 첫날이 달라진다", () => {
    expect(weekStart(T, 0)).toBe("2026-11-29");
    expect(weekStart(T, 1)).toBe("2026-11-30");
    expect(dow("2026-12-06", 0)).toBe(0);
    expect(dow("2026-12-06", 1)).toBe(6);
    expect(weekdayOrder(1)).toEqual([1, 2, 3, 4, 5, 6, 0]);
  });
  it("달력에 그릴 주를 구한다", () => {
    expect(monthWeeks("2026-12-15", 0)).toEqual(["2026-11-29", "2026-12-06", "2026-12-13", "2026-12-20", "2026-12-27"]);
    expect(monthWeeks("2026-11-01", 0)).toHaveLength(5);
    expect(monthWeeks("2026-08-01", 1)).toHaveLength(6);
  });
});

describe("foldedCount", () => {
  // 줄 너비 100, 간격 10: 한 줄에 40짜리 알약이 둘 들어간다
  it("꼬리까지 다 들어가면 전부 보여 준다", () => {
    expect(foldedCount([40, 40, 40], 100, 10, 2, 40, 90)).toBe(3);
    expect(foldedCount([], 100, 10, 2, 40, 90)).toBe(0);
  });
  it("넘치면 접힌 꼬리가 마지막 줄 끝에 들어가는 만큼만 보여 준다", () => {
    expect(foldedCount([40, 40, 40, 40, 40], 100, 10, 2, 40, 40)).toBe(3);
    expect(foldedCount([40, 40, 40, 40, 40], 100, 10, 2, 40, 90)).toBe(2);
  });
  it("줄보다 넓은 알약도 한 줄을 차지한다", () => {
    expect(foldedCount([150, 40], 100, 10, 2, 40, 90)).toBe(2);
    expect(foldedCount([150, 40, 40], 100, 10, 2, 40, 90)).toBe(1);
  });
});

describe("layoutWeek", () => {
  it("겹치지 않게 줄을 배정하고 주를 넘는 막대를 표시한다", () => {
    const segs = layoutWeek([span(1, "2026-11-30", "2026-12-02"), span(2, "2026-12-01", "2026-12-01"), span(3, "2026-12-03", "2026-12-08"), span(4, "", "")], "2026-11-30");
    expect(segs.map((s) => [s.item.id, s.col, s.span, s.lane, s.contL, s.contR])).toEqual([
      [1, 0, 3, 0, false, false],
      [2, 1, 1, 1, false, false],
      [3, 3, 4, 0, false, true],
    ]);
    const [next] = layoutWeek([span(3, "2026-12-03", "2026-12-08")], "2026-12-07");
    expect([next?.col, next?.span, next?.contL, next?.contR]).toEqual([0, 2, true, false]);
  });

  it("반복의 예정 건은 먼저 시작해도 실제 업무 다음 줄을 받는다", () => {
    const segs = layoutWeek([{ ...span(1, "2026-11-30", "2026-12-02"), planned: true }, span(2, "2026-12-01", "2026-12-01")], "2026-11-30");
    expect(segs.map((s) => [s.item.id, s.lane])).toEqual([
      [2, 0],
      [1, 1],
    ]);
  });
});

describe("달력 순서", () => {
  it("먼저 시작한 것, 같은 날이면 시각 있는 것을 시각순으로, 그다음 등록순", () => {
    const items = [
      { ...span(1, "2026-12-03", "2026-12-03"), time: "" },
      { ...span(2, "2026-12-03", "2026-12-03"), time: "14:00" },
      { ...span(3, "2026-12-03", "2026-12-03"), time: "09:30" },
      { ...span(4, "2026-12-02", "2026-12-03"), time: "" },
    ];
    expect([...items].sort(calendarOrder).map((t) => t.id)).toEqual([4, 3, 2, 1]);
  });
  it("오른쪽 칸 순서는 달력 칸의 줄 순서를 따른다 (빈 줄에 나중 것이 들어간 경우)", () => {
    // 1 은 월~화, 2 는 화~금, 3 은 수요일 하루. 3 은 1 이 비운 첫 줄에 들어가 수요일 칸에서 2 보다 위에 있다.
    const items = [span(1, "2026-11-30", "2026-12-01"), span(2, "2026-12-01", "2026-12-04"), span(3, "2026-12-02", "2026-12-02")];
    const onWednesday = [items[1]!, items[2]!];
    expect(onWednesday.sort(laneOrder(items, "2026-11-29", (t) => String(t.id))).map((t) => t.id)).toEqual([3, 2]);
  });
});

describe("쉬는 날", () => {
  it("여러 날 항목은 쉬는 날에도 기간 안이면 그날에 있다", () => {
    const report = span(9, "2026-12-23", "2026-12-28");
    expect(["2026-12-22", "2026-12-23", "2026-12-25", "2026-12-27", "2026-12-28", "2026-12-29"].map((d) => isActiveOn(report, d))).toEqual([false, true, true, true, true, false]);
    expect(isActiveOn(span(1, "", ""), "2026-12-23")).toBe(false);
  });
  it("설정한 쉬는 요일 · 공휴일을 따른다", () => {
    const sundayOnly = offDayChecker({ "2026-12-25": "성탄절" }, [0], false);
    expect(["2026-12-25", "2026-12-26", "2026-12-27"].map(sundayOnly)).toEqual([false, false, true]);
  });
});

describe("빠른 입력의 일정 정하기", () => {
  const none = { start: "", due: "" } as const;
  const d = (start: string, due = start) => ({ start, due });

  it("글에 적은 날짜가 고른 날짜보다 먼저다", () => {
    expect(quickSchedule(d("2026-12-10"), d("2026-12-20", "2026-12-22"), "", "")).toMatchObject(d("2026-12-10"));
    expect(quickSchedule(none, d("2026-12-20", "2026-12-22"), "", "")).toMatchObject(d("2026-12-20", "2026-12-22"));
    expect(quickSchedule(none, d("2026-12-20", ""), "", "")).toMatchObject(d("2026-12-20"));
  });

  it("날짜가 없으면 시각이 없고, 하루짜리의 거꾸로 된 종료 시각은 뺀다", () => {
    expect(quickSchedule(none, none, "09:00", "10:00")).toMatchObject({ time: "", dueTime: "" });
    expect(quickSchedule(none, d("2026-12-10"), "09:00", "08:00")).toMatchObject({ time: "09:00", dueTime: "" });
    expect(quickSchedule(none, d("2026-12-10", "2026-12-11"), "09:00", "08:00")).toMatchObject({ time: "09:00", dueTime: "08:00" });
    expect(quickSchedule(none, d("2026-12-10"), "", "10:00")).toMatchObject({ time: "", dueTime: "" });
  });

  it("달력에서 누른 날짜: 하루 · 마감일 받기 · 시작일 옮기기", () => {
    expect(pickQuickDate(d("2026-12-10"), "2026-12-12", false, "start")).toEqual({ ...d("2026-12-12"), next: null });
    expect(pickQuickDate(d("2026-12-10"), "", true, "due")).toEqual({ ...d(""), next: null });
    expect(pickQuickDate(d("2026-12-10"), "2026-12-14", true, "due")).toEqual({ ...d("2026-12-10", "2026-12-14"), next: null });
    // 시작일을 옮겨도 마감일이 뒤에 남으면 기간 그대로 닫고, 아니면 하루로 두고 마감일을 이어서 받는다
    expect(pickQuickDate(d("2026-12-10", "2026-12-14"), "2026-12-12", true, "start")).toEqual({ ...d("2026-12-12", "2026-12-14"), next: null });
    expect(pickQuickDate(d("2026-12-10", "2026-12-14"), "2026-12-15", true, "start")).toEqual({ ...d("2026-12-15"), next: "due" });
    expect(pickQuickDate(d("2026-12-10"), "2026-12-08", true, "start")).toEqual({ ...d("2026-12-08"), next: "due" });
  });
});
