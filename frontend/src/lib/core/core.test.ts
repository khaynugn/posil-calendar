import { describe, expect, it } from "vitest";
import { dow, monthWeeks, weekStart, weekdayOrder } from "./dates";
import { offDayChecker } from "./holidays";
import { calendarOrder, isActiveOn, laneOrder, layoutWeek, runsOf, type Span } from "./layout";
import { parseQuick, stripQuick } from "./parseQuick";

const T = "2026-12-01"; // 화요일
const span = (id: number, start: string, due: string): Span => ({ id, start, due });

describe("parseQuick", () => {
  const q = (s: string) => parseQuick(s, T, 0);

  it("기한 · 우선순위 · 칩을 한 줄에서 나눈다", () => {
    expect(q("금요일까지 견적 비교 !높음 #구매")).toMatchObject({ title: "견적 비교", start: "2026-12-04", due: "2026-12-04", prio: 1, chips: ["구매"] });
  });
  it("같은 칩을 두 번 적어도 한 번만 붙인다", () => {
    expect(q("회의록 정리 #문서 #회의 #문서").chips).toEqual(["문서", "회의"]);
  });
  it("기간을 읽는다", () => {
    expect(q("12/8~12/10 VM 테스트 #기획회의")).toMatchObject({ title: "VM 테스트", start: "2026-12-08", due: "2026-12-10", prio: 2, chips: ["기획회의"] });
    expect(q("내일 3일간 가이드 보완 !낮음")).toMatchObject({ title: "가이드 보완", start: "2026-12-02", due: "2026-12-04", prio: 3, chips: [] });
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
    expect(q("오늘의집 견적 확인")).toEqual({ title: "오늘의집 견적 확인", start: "", due: "", prio: 2, chips: [], tokens: [] });
    expect(q("메모리 1.5배 증설 검토").start).toBe("");
    expect(q("   ").title).toBe("");
  });
  it("'다음주' 는 주 시작 요일 설정을 따른다", () => {
    const sunday = "2026-12-06";
    expect(parseQuick("다음주 수요일 회의", sunday, 0).start).toBe("2026-12-16"); // 일요일 시작: 일요일은 새 주의 첫날
    expect(parseQuick("다음주 수요일 회의", sunday, 1).start).toBe("2026-12-09"); // 월요일 시작: 일요일은 그 주의 마지막 날
  });
  it("시각은 읽지 않는다", () => {
    expect(q("내일 14:00 주간 회의")).toMatchObject({ title: "14:00 주간 회의", start: "2026-12-02" });
    expect(q("3시 방향 점검").title).toBe("3시 방향 점검");
  });
  it("값으로 읽은 말의 자리를 글에 나온 순서로 알려 준다", () => {
    const text = "금요일까지 견적 비교 !높음 #구매";
    const words = q(text).tokens.map((t) => [t.kind, text.slice(t.from, t.to)]);
    expect(words).toEqual([["date", "금요일까지"], ["prio", "!높음"], ["chip", "#구매"]]);
    const range = "12/8~12/10  3일간 VM";
    expect(q(range).tokens.map((t) => range.slice(t.from, t.to))).toEqual(["12/8", "12/10", "3일간"]);
    expect(q("회의 !").tokens).toEqual([{ from: 3, to: 4, kind: "prio" }]);
  });
});

describe("stripQuick", () => {
  const strip = (s: string, kind: "date" | "prio" | "chip") => stripQuick(s, kind, T, 0);

  it("고른 종류의 말만 글에서 지운다", () => {
    expect(strip("내일 주간 회의 !높음 #팀", "date")).toBe("주간 회의 !높음 #팀");
    expect(strip("내일 주간 회의 !높음 #팀", "prio")).toBe("내일 주간 회의 #팀");
    expect(strip("내일 주간 회의 !높음 #팀", "chip")).toBe("내일 주간 회의 !높음");
  });
  it("기간을 지우면 사이의 물결표도 함께 지운다", () => {
    expect(strip("12/8~12/10 VM 테스트", "date")).toBe("VM 테스트");
    expect(strip("VM 테스트 12/8 ~ 12/10", "date")).toBe("VM 테스트");
  });
  it("지운 자리가 이어져 새로 읽히는 말도 지운다", () => {
    expect(strip("12월 내일 5일 회의", "date")).toBe("회의");
  });
  it("그 종류의 말이 없으면 글을 그대로 둔다", () => {
    expect(strip("주간  회의 ", "date")).toBe("주간  회의 ");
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

describe("쉬는 날 비우기", () => {
  const isOffDay = offDayChecker({ "2026-12-25": "성탄절" });
  const runs = (item: Span, ws: string) => runsOf(layoutWeek([item], ws)[0]!, ws, isOffDay);

  it("성탄절과 주말은 비우고 평일만 칠한다", () => {
    const report = span(9, "2026-12-23", "2026-12-28");
    expect(runs(report, "2026-12-20")).toEqual([[3, 2]]); // 수 · 목
    expect(runs(report, "2026-12-27")).toEqual([[1, 1]]); // 일요일은 비우고 월요일만
    expect(runs(span(11, "2026-12-21", "2026-12-31"), "2026-12-20")).toEqual([[1, 4]]);
    expect(runs(span(12, "2026-12-21", "2026-12-23"), "2026-12-20")).toEqual([[1, 3]]);
  });
  it("시작일 · 마감일은 쉬는 날이어도 칠한다", () => {
    expect(runs(span(10, "2026-12-24", "2026-12-25"), "2026-12-20")).toEqual([[4, 2]]);
    expect(isActiveOn(span(10, "2026-12-24", "2026-12-25"), "2026-12-25", isOffDay)).toBe(true);
  });
  it("건너뛴 날에는 그 업무가 없는 것으로 본다", () => {
    const report = span(9, "2026-12-23", "2026-12-28");
    expect(isActiveOn(report, "2026-12-24", isOffDay)).toBe(true);
    expect(isActiveOn(report, "2026-12-25", isOffDay)).toBe(false);
    expect(isActiveOn(report, "2026-12-29", isOffDay)).toBe(false);
  });
  it("설정한 쉬는 요일 · 공휴일을 따른다", () => {
    const sundayOnly = offDayChecker({ "2026-12-25": "성탄절" }, [0], false);
    expect(["2026-12-25", "2026-12-26", "2026-12-27"].map(sundayOnly)).toEqual([false, false, true]);
  });
});
