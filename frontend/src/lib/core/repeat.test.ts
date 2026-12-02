import { describe, expect, it } from "vitest";
import cases from "../../../../internal/domain/testdata/repeat_cases.json";
import { offDayChecker } from "./holidays";
import { itemKey, nextOccurrence, occurrencesBetween, plannedBetween } from "./repeat";

// Go 테스트의 사례 중 쉬는 날에 걸리는 것은 성탄절뿐이다.
const isOff = offDayChecker({ "2026-12-25": "성탄절" });
const starts = (list: { start: string }[]) => list.map((o) => o.start);

describe("반복 예정", () => {
  it.each(cases)("Go 와 같은 다음 날짜: $name", (c) => {
    expect(nextOccurrence(c, c.today, isOff)).toEqual({ start: c.wantStart, due: c.wantDue });
  });

  it("지금 건 다음부터 이어서 계산한다 (지금 건은 넣지 않는다)", () => {
    const weekly = { start: "2026-12-04", due: "2026-12-04", repeat: "weekly" };
    expect(starts(occurrencesBetween(weekly, "2026-12-02", "2026-11-01", "2026-12-31", isOff))).toEqual(["2026-12-11", "2026-12-18", "2026-12-25"]);
  });

  it("매일은 쉬는 날을 건너뛴다", () => {
    const daily = { start: "2026-12-23", due: "2026-12-23", repeat: "daily" };
    expect(starts(occurrencesBetween(daily, "2026-12-23", "2026-12-01", "2026-12-29", isOff))).toEqual(["2026-12-24", "2026-12-28", "2026-12-29"]);
  });

  it("매월 말일은 건마다 이어 계산해 말일을 따라간다", () => {
    const monthly = { start: "2027-01-31", due: "2027-01-31", repeat: "monthly" };
    expect(starts(occurrencesBetween(monthly, "2027-01-01", "2027-01-01", "2027-05-31", isOff))).toEqual(["2027-02-28", "2027-03-31", "2027-04-30", "2027-05-31"]);
  });

  it("기간 앞쪽은 빼고, 기간에 걸친 여러 날 건은 넣는다", () => {
    const yearly = { start: "2026-12-30", due: "2027-01-02", repeat: "yearly" };
    expect(occurrencesBetween(yearly, "2026-12-02", "2029-01-03", "2030-12-31", isOff)).toEqual([
      { start: "2029-12-30", due: "2030-01-02" },
      { start: "2030-12-30", due: "2031-01-02" },
    ]);
    // 2028-12-30 ~ 2029-01-02 는 1/1 ~ 1/2 이 기간에 걸친다
    expect(starts(occurrencesBetween(yearly, "2026-12-02", "2029-01-02", "2029-01-02", isOff))).toEqual(["2028-12-30"]);
  });

  it("기한이 지난 지금 건의 다음 건은 오늘 이후에 온다", () => {
    const late = { start: "2026-11-20", due: "2026-11-20", repeat: "weekly" };
    expect(nextOccurrence(late, "2026-12-02", isOff)?.start).toBe("2026-12-04");
  });

  it("반복이 없거나 날짜가 없으면 예정이 없다", () => {
    expect(occurrencesBetween({ start: "2026-12-04", due: "2026-12-04", repeat: "" }, "2026-12-01", "2026-12-01", "2027-12-31", isOff)).toEqual([]);
    expect(occurrencesBetween({ start: "", due: "", repeat: "weekly" }, "2026-12-01", "2026-12-01", "2027-12-31", isOff)).toEqual([]);
  });

  it("예정 건은 원래 업무를 복사하고 기간만 바꾸며, 구분 키가 겹치지 않는다", () => {
    const task = { id: 7, title: "주간보고", start: "2026-12-04", due: "2026-12-04", repeat: "weekly" };
    const planned = plannedBetween([task], "2026-12-02", "2026-12-01", "2026-12-20", isOff);
    expect(planned).toEqual([
      { ...task, start: "2026-12-11", due: "2026-12-11", planned: true },
      { ...task, start: "2026-12-18", due: "2026-12-18", planned: true },
    ]);
    expect(new Set([task, ...planned].map(itemKey)).size).toBe(3);
  });
});
