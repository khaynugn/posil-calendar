import { describe, expect, it } from "vitest";
import cases from "../../../../internal/domain/testdata/repeat_cases.json";
import { offDayChecker } from "./holidays";
import { expandSeries, isSeries, itemKey, occurrenceStarts, type SeriesLike } from "./repeat";

// Go 테스트(DefaultSettings)와 같이 주말 · 성탄절을 쉰다.
const isOff = offDayChecker({ "2026-12-25": "성탄절" });
const series = (over: Partial<SeriesLike>): SeriesLike => ({
  id: 1,
  start: "2026-12-01",
  due: "2026-12-01",
  repeat: "weekly",
  seriesId: 0,
  seriesDate: "",
  repeatUntil: "",
  skips: [],
  ...over,
});

describe("반복 펼치기", () => {
  it.each(cases)("Go 와 같은 반복 날짜: $name", (c) => {
    const s = series({ start: c.start, due: c.due, repeat: c.repeat, repeatUntil: c.until ?? "", skips: c.skips ?? [] });
    expect(occurrenceStarts(s, c.from, c.to, new Set(c.taken ?? []), isOff)).toEqual(c.want);
  });

  it("원본만 펼친다", () => {
    expect(isSeries(series({}))).toBe(true);
    expect(isSeries(series({ repeat: "" }))).toBe(false);
    expect(isSeries(series({ seriesId: 3 }))).toBe(false);
    expect(occurrenceStarts(series({ seriesId: 3 }), "2026-12-01", "2026-12-31", new Set(), isOff)).toEqual([]);
  });

  it("펼친 건은 날짜만 바뀐 처음 모양이고, 예외 건이 있는 날짜는 뺀다", () => {
    const meeting = { ...series({ id: 7, start: "2026-12-03", due: "2026-12-04" }), title: "주간 회의", status: "todo", doneAt: "", holdReason: "", logs: [] };
    const exception = { seriesId: 7, seriesDate: "2026-12-10" };
    const planned = expandSeries([meeting], [exception], "2026-12-01", "2026-12-20", isOff);
    expect(planned.map((p) => [p.start, p.due, p.seriesDate])).toEqual([
      ["2026-12-03", "2026-12-04", "2026-12-03"],
      ["2026-12-17", "2026-12-18", "2026-12-17"],
    ]);
    expect(planned.every((p) => p.planned && p.id === 7 && p.title === "주간 회의")).toBe(true);
    expect(new Set([meeting, ...planned].map(itemKey)).size).toBe(3);
  });
});
