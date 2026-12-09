import { describe, expect, it } from "vitest";
import cases from "../../../../internal/domain/testdata/repeat_cases.json";
import { offDayChecker } from "./holidays";
import { expandSeries, isSeries, itemKey, occurrenceStarts, openCounts, searchItems, type SeriesLike } from "./repeat";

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

describe("반복의 검색 · 개수", () => {
  // s203 재현과 같은 모양: StartSeries 가 남기는 원본 + 첫 날짜의 예외 건 (오늘 12/9)
  const today = "2026-12-09";
  const row = (over: Partial<SeriesLike> & { id: number; title: string; kind?: string; status?: string; chipIds?: number[] }) => ({
    ...series({ repeat: "" }),
    kind: "task",
    status: "todo",
    important: false,
    doneAt: "",
    holdReason: "",
    chipIds: [] as number[],
    checks: [],
    logs: [],
    ...over,
  });
  const plain = row({ id: 1, title: "일반 업무", start: "2026-12-10", due: "2026-12-10", chipIds: [9] });
  // 첫 날짜를 「이 날만 지우기」로 지운 매주 업무 (예외 건 없음)
  const exercise = row({ id: 2, title: "주간 운동", repeat: "weekly", skips: ["2026-12-01"], chipIds: [9] });
  // 첫 날짜를 끝낸 매주 업무
  const reading = row({ id: 3, title: "주간 독서", repeat: "weekly", start: "2026-12-02", due: "2026-12-02" });
  const readingFirst = row({ id: 4, title: "주간 독서", start: "2026-12-02", due: "2026-12-02", status: "done", seriesId: 3, seriesDate: "2026-12-02" });
  // 첫 날짜가 지난 매주 일정
  const meeting = row({ id: 5, title: "주간 회의", kind: "event", repeat: "weekly" });
  const meetingFirst = row({ id: 6, title: "주간 회의", kind: "event", seriesId: 5, seriesDate: "2026-12-01" });
  // 지난 날짜에 끝내지 못한 반복 업무 건
  const late = row({ id: 7, title: "주간 독서", start: "2026-12-07", due: "2026-12-07", seriesId: 3, seriesDate: "2026-12-07" });
  // 끝난 반복 (12/8 까지)
  const ended = row({ id: 8, title: "지난 반복", repeat: "weekly", repeatUntil: "2026-12-08" });
  const tasks = [plain, readingFirst, meetingFirst, late];
  const allSeries = [exercise, reading, meeting, ended];

  it("반복은 하나에 한 건, 등록한 날짜 또는 남은 가장 이른 날짜로 검색된다", () => {
    const items = searchItems(tasks, allSeries, isOff);
    expect(items.map((t) => [t.title, t.start, "planned" in t])).toEqual([
      ["일반 업무", "2026-12-10", false],
      ["주간 운동", "2026-12-08", true], // 12/1 을 지워 다음 날짜
      ["주간 독서", "2026-12-02", false], // 등록한 날짜의 예외 건
      ["주간 회의", "2026-12-01", false],
      ["지난 반복", "2026-12-01", true],
    ]);
  });

  it("끝나지 않은 반복은 1건, 지난 날짜에 못 끝낸 반복 건은 따로 센다", () => {
    const counts = openCounts(tasks, allSeries, today, isOff);
    // 업무: 일반 업무 + 주간 운동 + 주간 독서 + 밀린 12/7 독서 (끝난 반복은 빼고)
    expect(counts.tasks).toBe(4);
    expect(counts.events).toBe(1);
    expect(counts.byChip.get(9)).toBe(2);
  });

  it("남은 날짜를 모두 끝낸 반복은 세지 않는다", () => {
    // 12/9 까지 매주, 12/2 · 12/9 를 모두 끝냄
    const weekly = row({ id: 20, title: "끝낸 반복", repeat: "weekly", start: "2026-12-02", due: "2026-12-02", repeatUntil: "2026-12-09" });
    const doneAt = (id: number, date: string) => row({ id, title: "끝낸 반복", start: date, due: date, status: "done", seriesId: 20, seriesDate: date });
    expect(openCounts([doneAt(21, "2026-12-02"), doneAt(22, "2026-12-09")], [weekly], today, isOff).tasks).toBe(0);
    // 오늘 것만 끝냈고 다음 주가 남았으면 1건
    const ongoing = { ...weekly, repeatUntil: "" };
    expect(openCounts([doneAt(22, "2026-12-09")], [ongoing], today, isOff).tasks).toBe(1);
  });
});
