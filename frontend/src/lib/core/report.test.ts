import { describe, expect, it } from "vitest";
import { dayAndTime, yymmdd } from "./dates";
import { hotkeyFromEvent, hotkeyKeys } from "./hotkey";
import { offDayChecker } from "./holidays";
import { buildReport, reportRange, type ReportOptions, type ReportTask } from "./report";

const T = "2026-12-01"; // 화요일
const isOff = offDayChecker({ "2026-12-25": "성탄절" });

const task = (id: number, start: string, due: string, over: Partial<ReportTask> = {}): ReportTask => ({
  id,
  kind: "task",
  title: `t${id}`,
  start,
  due,
  status: "todo",
  important: false,
  doneAt: "",
  holdReason: "",
  chipIds: [],
  checks: [],
  logs: [],
  ...over,
});

const tasks = [
  task(1, T, T, { status: "done", doneAt: T, chipIds: [1] }),
  task(2, "2026-11-30", "2026-12-02", {
    status: "doing",
    checks: [{ done: true }, { done: false }],
    logs: [
      { date: T, text: "메모", auto: false },
      { date: T, text: "상태 대기 → 진행중", auto: true },
    ],
  }),
  task(3, "2026-11-25", "2026-11-27", { status: "hold", holdReason: "회신 대기" }),
  task(4, "2026-12-02", "2026-12-04"),
  task(5, "2026-11-27", "2026-11-27", { status: "done", doneAt: "2026-11-27" }),
  task(6, "2026-12-02", "2026-12-02", { kind: "event" }), // 일정은 다음 할 일에 들어가지 않는다
];
const options: ReportOptions = { range: "today", from: T, to: T, group: "status", markdown: false };
const report = (o: Partial<ReportOptions> = {}, weekFirst: 0 | 1 = 0) => buildReport(tasks, () => "ACME", { ...options, ...o }, T, weekFirst, isOff);

describe("업무 보고", () => {
  it("오늘 한 일: 완료 · 진행 중(메모) · 멈춤 · 다음 근무일 할 일", () => {
    const r = report();
    expect(r.counts).toEqual({ done: 1, doing: 1, hold: 1 });
    expect(r.text).toBe(
      [
        "오늘 한 일  12/1 (화)",
        "",
        "■ 완료 (1건)",
        "- [ACME] t1",
        "",
        "■ 진행 중 (1건)",
        "- t2 (50%)",
        "  · 12/1 메모",
        "",
        "■ 멈춤 (1건)",
        "- t3: 회신 대기",
        "",
        "■ 12/2 (수) 할 일",
        "- t4 (~12/4)",
      ].join("\n"),
    );
  });
  it("칩별로 묶고 마크다운 제목을 쓴다", () => {
    const text = report({ group: "chip", markdown: true }).text;
    expect(text).toMatch(/^# 오늘 한 일/);
    expect(text).toMatch(/## ACME\n- t1 \(완료\)/);
    expect(text).toMatch(/## 기타\n- t2 \(진행 50%\)\n {2}· 12\/1 메모\n- t3 \(멈춤: 회신 대기\)/);
  });
  it("기간에 따라 끝낸 일을 센다", () => {
    expect(report({ range: "last" }).counts.done).toBe(1);
    const year = report({ range: "year" });
    expect(year.range).toEqual(["2026-01-01", "2026-12-31"]);
    expect(year.counts.done).toBe(2);
    expect(year.text.split("\n")[0]).toBe("2026년 한 일  1/1 (목) ~ 12/31 (목)");
    // 직접 고른 기간은 앞뒤가 뒤집혀 있어도 된다.
    expect(report({ range: "custom", from: "2026-11-30", to: "2026-11-20" }).range).toEqual(["2026-11-20", "2026-11-30"]);
  });
  it("주 시작 요일 설정을 따른다", () => {
    expect(reportRange({ ...options, range: "week" }, T, 0)).toEqual(["2026-11-29", "2026-12-05"]);
    expect(reportRange({ ...options, range: "week" }, T, 1)).toEqual(["2026-11-30", "2026-12-06"]);
    expect(reportRange({ ...options, range: "last" }, T, 1)).toEqual(["2026-11-23", "2026-11-29"]);
  });
  it("다음 할 일은 쉬는 날을 건너뛴 날짜로 적는다", () => {
    const friday = buildReport([task(9, "2026-12-28", "2026-12-28")], () => "", { ...options, range: "today" }, "2026-12-24", 0, isOff);
    expect(friday.text).toContain("■ 12/28 (월) 할 일\n- t9");
  });
  it("기록이 없으면 그렇게 적는다", () => {
    expect(buildReport([], () => "", options, T, 0, isOff).text).toMatch(/기록된 일이 없습니다/);
  });
});

describe("단축키 표기", () => {
  const key = (code: string, mods: Partial<Record<"ctrlKey" | "altKey" | "shiftKey" | "metaKey", boolean>> = {}) =>
    hotkeyFromEvent({ ctrlKey: false, altKey: false, shiftKey: false, metaKey: false, code, ...mods });

  it("눌린 조합을 Go 가 읽는 모양으로 바꾼다", () => {
    expect(key("Space", { ctrlKey: true, altKey: true })).toEqual({ ok: true, hotkey: "Ctrl+Alt+Space" });
    expect(key("KeyK", { ctrlKey: true, shiftKey: true })).toEqual({ ok: true, hotkey: "Ctrl+Shift+K" });
    expect(key("Digit1", { metaKey: true, shiftKey: true })).toEqual({ ok: true, hotkey: "Shift+Super+1" });
    expect(key("F9", { altKey: true })).toEqual({ ok: true, hotkey: "Alt+F9" });
    expect(key("Backquote", { altKey: true })).toEqual({ ok: true, hotkey: "Alt+`" });
  });
  it("쓸 수 없는 조합은 이유를 알려 준다", () => {
    expect(key("ControlLeft", { ctrlKey: true })).toEqual({ ok: false, reason: "modifier-only" });
    expect(key("KeyK", { shiftKey: true })).toEqual({ ok: false, reason: "need-modifier" });
    expect(key("KeyK")).toEqual({ ok: false, reason: "need-modifier" });
    // 다른 프로그램이 흔히 쓰는 조합은 받지 않는다.
    expect(key("KeyC", { ctrlKey: true })).toEqual({ ok: false, reason: "too-common" });
    expect(key("Digit1", { metaKey: true })).toEqual({ ok: false, reason: "too-common" });
    expect(key("F4", { altKey: true })).toEqual({ ok: false, reason: "too-common" });
    expect(key("F4", { altKey: true, ctrlKey: true }).ok).toBe(true);
    expect(key("Backquote", { ctrlKey: true })).toEqual({ ok: false, reason: "too-common" });
    expect(key("Comma", { ctrlKey: true })).toEqual({ ok: false, reason: "unsupported" });
    expect(key("F13", { ctrlKey: true })).toEqual({ ok: false, reason: "unsupported" });
  });
  it("화면에는 키 하나씩 보여 준다", () => {
    expect(hotkeyKeys("Ctrl+Alt+Space")).toEqual(["Ctrl", "Alt", "Space"]);
    expect(hotkeyKeys("Shift+Super+1")).toEqual(["Shift", "Win", "1"]);
  });
  it("Mac 에서는 Mac 키 이름으로 보이고 Cmd+` 를 받지 않는다", () => {
    expect(hotkeyKeys("Ctrl+Alt+Super+K", true)).toEqual(["Control", "Option", "Cmd", "K"]);
    const cmdBackquote = { ctrlKey: false, altKey: false, shiftKey: false, metaKey: true, code: "Backquote" };
    expect(hotkeyFromEvent(cmdBackquote, true)).toEqual({ ok: false, reason: "too-common" });
    expect(hotkeyFromEvent(cmdBackquote, false)).toEqual({ ok: true, hotkey: "Super+`" });
  });
});

describe("시각 표기", () => {
  it("마지막 백업 시각을 오늘 기준으로 짧게 적는다", () => {
    const at = (day: number, hour: number) => new Date(2026, 11, day, hour, 5).toISOString();
    expect(dayAndTime(at(1, 18), T)).toBe("오늘 18:05");
    expect(dayAndTime(at(0, 9), T)).toBe("어제 09:05"); // 12월 0일 = 11월 30일
    expect(dayAndTime(new Date(2026, 10, 27, 18, 0).toISOString(), T)).toBe("11/27 18:00");
    expect(dayAndTime("", T)).toBe("");
  });
  it("파일 이름용 날짜", () => {
    expect(yymmdd(T)).toBe("261201");
  });
});
