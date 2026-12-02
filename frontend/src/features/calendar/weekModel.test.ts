import { describe, expect, it } from "vitest";
import { offDayChecker } from "$lib/core/holidays";

const isOffDay = offDayChecker({ "2026-12-25": "성탄절" });
import type { Span } from "$lib/core/layout";
import { buildWeek, lanesThatFit, MIN_WEEK_HEIGHT } from "./weekModel";

const span = (id: number, start: string, due: string): Span => ({ id, start, due });
const never = () => false;

describe("buildWeek", () => {
  it("쉬는 날을 건너뛴 막대는 덩어리와 잇는 선으로 나뉜다", () => {
    // 12/23(수)~12/28(월): 성탄절(금) · 토 · 일을 건너뛴다.
    const report = span(1, "2026-12-23", "2026-12-28");
    const first = buildWeek([report], "2026-12-20", 3, isOffDay);
    expect(first.pieces.map((p) => [p.col, p.len, p.lead, p.startsHere, p.endsHere, p.flatRight])).toEqual([[3, 2, true, true, false, false]]);
    expect(first.connectors.map((c) => [c.col, c.span, c.flatRight])).toEqual([[3, 4, true]]);

    const second = buildWeek([report], "2026-12-27", 3, isOffDay);
    expect(second.pieces.map((p) => [p.col, p.len, p.startsHere, p.endsHere, p.flatLeft])).toEqual([[1, 1, false, true, false]]);
    expect(second.connectors.map((c) => [c.col, c.span, c.flatLeft])).toEqual([[0, 2, true]]);
  });

  it("쉬는 날을 비우지 않으면 주 끝까지 이어 칠하고 모서리를 붙인다", () => {
    const week = buildWeek([span(1, "2026-12-23", "2026-12-28")], "2026-12-20", 3, never);
    expect(week.pieces.map((p) => [p.col, p.len, p.flatRight])).toEqual([[3, 4, true]]);
    expect(week.connectors).toEqual([]);
  });

  it("줄이 모자란 항목은 날짜별 '+N' 으로 센다", () => {
    const items = [span(1, "2026-12-03", "2026-12-03"), span(2, "2026-12-03", "2026-12-03"), span(3, "2026-12-03", "2026-12-04")];
    const week = buildWeek(items, "2026-11-29", 2, never);
    expect(week.pieces).toHaveLength(2);
    expect(week.days.map((d) => d.hidden)).toEqual([0, 0, 0, 0, 1, 0, 0]); // 기간이 긴 것이 위로 가므로 하루짜리 하나가 밀린다
  });
});

describe("lanesThatFit", () => {
  it("높이에 들어가는 줄 수를 구한다", () => {
    expect(lanesThatFit(140)).toBe(3);
    expect(lanesThatFit(131)).toBe(3);
    expect(lanesThatFit(130)).toBe(2);
  });

  it("주는 최소 높이 아래로 줄지 않으므로 낮은 창에서도 두 줄은 그린다", () => {
    expect(MIN_WEEK_HEIGHT).toBe(102);
    expect(lanesThatFit(MIN_WEEK_HEIGHT)).toBe(2);
    expect(lanesThatFit(82)).toBe(2); // 창 높이 720 에 6주짜리 달
    expect(lanesThatFit(0)).toBe(2); // 높이를 재기 전
  });
});
