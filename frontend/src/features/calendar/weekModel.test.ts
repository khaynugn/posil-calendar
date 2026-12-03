import { describe, expect, it } from "vitest";
import { offDayChecker } from "$lib/core/holidays";

const isOffDay = offDayChecker({ "2026-12-25": "성탄절" });
import type { Span } from "$lib/core/layout";
import { buildWeek, fitWeek, lanesThatFit, MIN_WEEK_HEIGHT, monthOfWeek, revealTop, weekHeightFor } from "./weekModel";

describe("연속 달력", () => {
  it("주 높이는 달력 높이의 5분의 1, 막대 두 줄 높이보다 낮아지지 않는다", () => {
    expect(weekHeightFor(628)).toBe(125);
    expect(weekHeightFor(300)).toBe(MIN_WEEK_HEIGHT);
  });
  it("달이 바뀌는 주는 가운데 날이 든 달로 친다", () => {
    expect(monthOfWeek("2026-11-29")).toBe("2026-12-01"); // 11/29 ~ 12/5: 가운데 12/2
    expect(monthOfWeek("2026-05-24")).toBe("2026-05-01"); // 5/24 ~ 5/30
    expect(monthOfWeek("2026-05-28")).toBe("2026-05-01"); // 5/28(목) ~ 6/3: 가운데 5/31
    expect(monthOfWeek("2026-05-29")).toBe("2026-06-01"); // 5/29 ~ 6/4: 가운데 6/1
  });
  it("이미 보이는 주는 스크롤하지 않고, 위 · 아래에 있으면 가장 가까운 끝에 맞춘다", () => {
    expect(revealTop(3, 100, 250, 500)).toBeNull(); // 300~400 은 250~750 안
    expect(revealTop(2, 100, 250, 500)).toBe(200); // 200~300: 위가 잘림
    expect(revealTop(8, 100, 250, 500)).toBe(400); // 800~900: 아래 밖
  });
});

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
    expect(week.days.map((d) => d.hidden)).toEqual([0, 0, 0, 0, 1, 1, 0]); // 등록순으로 줄을 받으므로 나중에 등록한 이틀짜리가 밀린다
  });

  it("넘치는 날이 있으면 칸 맨 아래 '+N개' 줄 자리를 비운다", () => {
    const items = [1, 2, 3, 4].map((id) => span(id, "2026-12-03", "2026-12-03"));
    expect(fitWeek(items, "2026-11-29", 140, never).pieces).toHaveLength(2); // 3줄 높이지만 한 줄을 "+2개" 에 내준다
    expect(fitWeek(items.slice(0, 3), "2026-11-29", 140, never).pieces).toHaveLength(3); // 다 들어가면 세 줄을 모두 쓴다
  });
});

describe("lanesThatFit", () => {
  it("높이에 들어가는 줄 수를 구한다", () => {
    expect(lanesThatFit(140)).toBe(3);
    expect(lanesThatFit(125)).toBe(3);
    expect(lanesThatFit(124)).toBe(2);
  });

  it("주는 최소 높이 아래로 줄지 않으므로 낮은 창에서도 두 줄은 그린다", () => {
    expect(MIN_WEEK_HEIGHT).toBe(118);
    expect(lanesThatFit(MIN_WEEK_HEIGHT)).toBe(2);
    expect(lanesThatFit(MIN_WEEK_HEIGHT, true)).toBe(2); // "+N개" 줄을 비워도 두 줄은 남는다
    expect(lanesThatFit(82)).toBe(2); // 창 높이 720 에 6주짜리 달
    expect(lanesThatFit(0)).toBe(2); // 높이를 재기 전
  });
});
