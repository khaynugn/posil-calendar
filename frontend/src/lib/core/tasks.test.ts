import { describe, expect, it } from "vitest";
import {
  calendarItems,
  checkProgress,
  customRemind,
  durationLabel,
  editedRange,
  movedRange,
  periodLabel,
  readTime,
  remindLabel,
  resizedRange,
  rowNote,
  searchTasks,
  shiftedEndTime,
  slotOf,
  summarizeDay,
  timeSlots,
  undatedTasks,
  filterTasks,
  type TaskLike,
} from "./tasks";

const T = "2026-12-04"; // 금요일

let seq = 0;
const task = (title: string, start: string, due: string, over: Partial<TaskLike> = {}): TaskLike => ({
  id: ++seq,
  kind: "task",
  title,
  start,
  due,
  status: "todo",
  important: false,
  doneAt: "",
  chipIds: [],
  checks: [],
  ...over,
});
const titles = (list: TaskLike[]) => list.map((t) => t.title);

describe("그날 정리", () => {
  const tasks = [
    task("가이드 보완", "2026-12-02", T, { important: true }),
    task("설계서 갱신", "2026-12-03", "2026-12-09"),
    task("결과 회수", "2026-11-27", "2026-12-01", { status: "hold" }),
    task("기안 상신", T, T, { status: "done", doneAt: T }),
    task("랙 위치 협의", "", "", { status: "done", doneAt: T }),
    task("다음 주 업무", "2026-12-07", "2026-12-08"),
    task("날짜 미정 업무", "", ""),
    task("미리 끝낸 업무", "2026-12-10", "2026-12-10", { status: "done", doneAt: T }),
    task("오후반차", T, T, { kind: "event" }),
    task("지난 반차", "2026-12-02", "2026-12-02", { kind: "event" }),
  ];

  it("일정 · 기한 지남 · 할 일 · 완료로 나눈다", () => {
    const day = summarizeDay(tasks, T, T);
    // 일정은 끝내지 않아도 기한 지남에 뜨지 않는다.
    expect(titles(day.events)).toEqual(["오후반차"]);
    expect(titles(day.overdue)).toEqual(["결과 회수"]);
    expect(titles(day.todo)).toEqual(["가이드 보완", "설계서 갱신"]);
    // 날짜 미정이던 업무도 그날 끝냈으면 완료에 나온다.
    expect(titles(day.done)).toEqual(["기안 상신", "랙 위치 협의"]);
  });
  it("날짜가 있는 업무는 일찍 끝내도 끝낸 날이 아니라 제 날짜에 나온다", () => {
    expect(titles(summarizeDay(tasks, "2026-12-10", T).done)).toEqual(["미리 끝낸 업무"]);
  });
  it("기한 지남은 오늘을 볼 때만 나온다", () => {
    expect(summarizeDay(tasks, "2026-12-03", T).overdue).toEqual([]);
  });
  it("여러 날 업무는 주말에도 그날 할 일에 나온다", () => {
    expect(titles(summarizeDay(tasks, "2026-12-05", T).todo)).toEqual(["설계서 갱신"]);
  });
  it("날짜 미정은 끝내지 않은 업무만, 우선순위 순으로", () => {
    const more = [...tasks, task("급한 확인", "", "", { important: true })];
    expect(titles(undatedTasks(more))).toEqual(["급한 확인", "날짜 미정 업무"]);
  });
});

describe("걸러 보기 · 검색", () => {
  const tasks = [
    task("견적 비교", T, T, { chipIds: [4] }),
    task("VM 테스트", T, T, { kind: "event", chipIds: [3], status: "done", doneAt: T }),
    task("랙 위치 협의", "", "", { chipIds: [4] }),
  ];

  const off = { chipIds: [], kind: null, hideDone: false };
  it("달력에는 날짜 있는 것만", () => {
    expect(titles(calendarItems(tasks))).toEqual(["견적 비교", "VM 테스트"]);
  });
  it("미완료는 끝낸 것만 빼고, 칩 · 분류와 함께 걸린다", () => {
    expect(titles(filterTasks(tasks, { ...off, hideDone: true }))).toEqual(["견적 비교", "랙 위치 협의"]);
    expect(filterTasks(tasks, { ...off, kind: "event", hideDone: true })).toHaveLength(0);
  });
  it("칩을 여러 개 고르면 하나라도 붙은 것을 모두 보여 준다", () => {
    expect(titles(filterTasks(tasks, { ...off, chipIds: [3, 4] }))).toEqual(["견적 비교", "VM 테스트", "랙 위치 협의"]);
    expect(titles(filterTasks(tasks, { ...off, chipIds: [3] }))).toEqual(["VM 테스트"]);
  });
  it("칩 · 분류로 거른다 (둘 다 걸면 둘 다 맞는 것만)", () => {
    expect(titles(filterTasks(tasks, { ...off, chipIds: [4] }))).toEqual(["견적 비교", "랙 위치 협의"]);
    expect(filterTasks(tasks, off)).toHaveLength(3);
    expect(titles(filterTasks(tasks, { ...off, kind: "event" }))).toEqual(["VM 테스트"]);
    expect(titles(filterTasks(tasks, { ...off, chipIds: [4], kind: "task" }))).toEqual(["견적 비교", "랙 위치 협의"]);
    expect(filterTasks(tasks, { ...off, chipIds: [4], kind: "event" })).toHaveLength(0);
  });
  it("제목으로 찾고 개수를 제한한다", () => {
    expect(titles(searchTasks(tasks, " vm "))).toEqual(["VM 테스트"]);
    expect(searchTasks(tasks, "  ")).toEqual([]);
    expect(searchTasks(tasks, "", 1)).toEqual([]);
    expect(searchTasks([...tasks, ...tasks, ...tasks], "견적", 2)).toHaveLength(2);
  });
});

describe("한 줄 표시", () => {
  it("상황에 맞는 짧은 글을 고른다", () => {
    expect(rowNote(task("늦은 일", "2026-12-01", "2026-12-02"), T)).toEqual({ text: "2일 지남", late: true });
    expect(rowNote(task("끝낸 일", "2026-12-01", "2026-12-02", { status: "done" }), T)).toEqual({ text: "", late: false });
    expect(rowNote(task("긴 일", T, "2026-12-09"), T)).toEqual({ text: "~12/9", late: false });
    expect(rowNote(task("단계 있는 일", T, T, { checks: [{ done: true }, { done: false }] }), T)).toEqual({ text: "1/2", late: false });
    expect(rowNote(task("그냥 일", T, T), T).text).toBe("");
    expect(rowNote(task("지난 일정", "2026-12-01", "2026-12-02", { kind: "event" }), T)).toEqual({ text: "~12/2", late: false });
  });
  it("기간과 진행률을 적는다", () => {
    expect(periodLabel({ start: T, due: T })).toBe("12/4 금");
    expect(periodLabel({ start: T, due: "2026-12-09" })).toBe("12/4~12/9");
    expect(periodLabel({ start: "", due: "" })).toBe("");
    expect(checkProgress(task("a", T, T, { checks: [{ done: true }, { done: true }, { done: false }] }))).toEqual({ done: 2, total: 3, percent: 67 });
    expect(checkProgress(task("b", T, T)).percent).toBe(0);
  });
});

describe("기간 바꾸기", () => {
  const range = { start: "2026-12-03", due: "2026-12-08" };

  it("끌어 옮기면 길이는 그대로, 잡은 칸이 놓은 날짜에 온다", () => {
    expect(movedRange(range, 0, "2026-12-10")).toEqual({ start: "2026-12-10", due: "2026-12-15" });
    expect(movedRange(range, 2, "2026-12-10")).toEqual({ start: "2026-12-08", due: "2026-12-13" });
    expect(movedRange({ start: "", due: "" }, 0, T)).toEqual({ start: T, due: T });
  });
  it("끝을 끌어도 반대쪽 끝을 넘지 못한다", () => {
    expect(resizedRange(range, "due", "2026-12-11")).toEqual({ start: "2026-12-03", due: "2026-12-11" });
    expect(resizedRange(range, "due", "2026-12-01")).toEqual({ start: "2026-12-03", due: "2026-12-03" });
    expect(resizedRange(range, "start", "2026-12-20")).toEqual({ start: "2026-12-08", due: "2026-12-08" });
  });
  it("날짜 칸을 고친다", () => {
    expect(editedRange(range, "due", "2026-12-10")).toEqual({ start: "2026-12-03", due: "2026-12-10" });
    expect(editedRange(range, "start", "")).toEqual({ start: "", due: "" });
    // 앞뒤가 뒤집히거나 반대쪽이 비어 있으면 그날 하루짜리가 된다.
    expect(editedRange(range, "start", "2026-12-20")).toEqual({ start: "2026-12-20", due: "2026-12-20" });
    expect(editedRange({ start: "", due: "" }, "due", T)).toEqual({ start: T, due: T });
  });
});

describe("시간 목록", () => {
  it("30분 단위로 하루를 늘어놓고, 기준 시각을 주면 그 뒤만 준다", () => {
    expect(timeSlots()).toHaveLength(48);
    expect(timeSlots().slice(0, 2)).toEqual(["00:00", "00:30"]);
    expect(timeSlots("14:00").slice(0, 2)).toEqual(["14:30", "15:00"]);
    expect(timeSlots("14:10")[0]).toBe("14:30");
    expect(timeSlots("23:20")).toEqual(["23:30"]);
    expect(timeSlots("23:30")).toEqual([]);
    expect(slotOf("14:10")).toBe("14:00");
    expect(slotOf("14:30")).toBe("14:30");
  });
  it("직접 적은 시각을 읽는다", () => {
    expect(readTime("14:10")).toBe("14:10");
    expect(readTime("1410")).toBe("14:10");
    expect(readTime(" 910 ")).toBe("09:10");
    expect(readTime("9")).toBe("09:00");
    expect(readTime("9:5")).toBeNull();
    expect(readTime("2400")).toBeNull();
    expect(readTime("1260")).toBeNull();
    expect(readTime("오후 2시")).toBeNull();
    expect(readTime("")).toBeNull();
  });
  it("길이를 짧게 적는다", () => {
    expect(durationLabel(30)).toBe("30분");
    expect(durationLabel(60)).toBe("1시간");
    expect(durationLabel(90)).toBe("1.5시간");
    expect(durationLabel(80)).toBe("1시간 20분");
    expect(durationLabel(0)).toBe("0분");
  });
});

describe("shiftedEndTime", () => {
  it("시작 시각을 옮기면 종료 시각도 같은 길이만큼 옮긴다", () => {
    expect(shiftedEndTime("08:00", "09:30", "10:00")).toBe("11:30");
    expect(shiftedEndTime("08:00", "09:30", "07:15")).toBe("08:45");
    // 하루를 넘으면 23:55 에서 멈춘다.
    expect(shiftedEndTime("08:00", "10:00", "23:00")).toBe("23:55");
  });
  it("길이를 모르면 새 시작보다 이를 때만 지운다", () => {
    expect(shiftedEndTime("", "09:00", "08:00")).toBe("09:00");
    expect(shiftedEndTime("", "09:00", "10:00")).toBe("");
    expect(shiftedEndTime("08:00", "07:00", "06:00")).toBe("07:00");
  });
  it("종료 시각이 없거나 시작 시각을 지우면 그대로 둔다", () => {
    expect(shiftedEndTime("08:00", "", "10:00")).toBe("");
    expect(shiftedEndTime("08:00", "09:00", "")).toBe("09:00");
  });
});

describe("항목 알림", () => {
  it("알림 값을 사람이 읽는 말로 적는다", () => {
    expect([-1, 0, 5, 30, 60, 90, 120, 1440, 2880].map(remindLabel)).toEqual(["안 함", "정시", "5분 전", "30분 전", "1시간 전", "90분 전", "2시간 전", "하루 전", "2일 전"]);
  });
  it("직접 설정은 1 이상의 정수, 30일까지만 받는다", () => {
    expect(customRemind(15, 1)).toBe(15);
    expect(customRemind(2, 60)).toBe(120);
    expect(customRemind(30, 1440)).toBe(43200);
    expect([customRemind(null, 1), customRemind(0, 60), customRemind(1.5, 60), customRemind(31, 1440), customRemind(721, 60)]).toEqual([null, null, null, null, null]);
  });
});
