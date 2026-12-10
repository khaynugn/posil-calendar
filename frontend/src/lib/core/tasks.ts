// 업무 목록에서 화면에 보여 줄 것을 골라내는 계산. 화면 틀도 Go 도 모르는 순수 함수다.
import { addDays, diffDays, md, weekdayName, type ISODate } from "./dates";
import { calendarOrder, isActiveOn } from "./layout";

// 종류 · 상태 값. Go 쪽 internal/domain/task.go 와 같아야 한다 (DB 의 CHECK 제약으로도 고정되어 있다).
const EVENT = "event";
export const STATUS = { todo: "todo", doing: "doing", hold: "hold", done: "done" } as const;

export const STATUS_LABEL: Record<string, string> = { todo: "대기", doing: "진행중", hold: "멈춤", done: "완료" };

/** 이 파일의 계산에 필요한 업무의 모양. 화면의 Task 가 그대로 들어온다. */
export interface TaskLike {
  id: number;
  /** "task" 또는 "event"(일정: 끝낼 필요가 없어 상태가 늘 대기다) */
  kind: string;
  title: string;
  /** 날짜 미정이면 start · due 가 빈 글자 */
  start: ISODate | "";
  due: ISODate | "";
  status: string;
  /** 중요 표시 (별) */
  important: boolean;
  doneAt: string;
  chipIds: number[];
  checks: { done: boolean }[];
}

export interface DateRange {
  start: ISODate | "";
  due: ISODate | "";
}

const compare = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);

/** 일정인지: 상태가 없고 기한 지남 · 업무 보고 · 칩 건수에 잡히지 않는다 */
export const isEvent = (t: TaskLike): boolean => t.kind === EVENT;

/** 끝낸 업무인지 */
export const isDone = (t: TaskLike): boolean => t.status === STATUS.done;

/** 중요한 것 먼저, 같으면 마감이 빠른 순 (날짜 미정은 뒤로) */
export const byImportance = (a: TaskLike, b: TaskLike): number =>
  Number(b.important) - Number(a.important) || compare(a.due || "9", b.due || "9") || a.id - b.id;

/** 왼쪽 메뉴의 걸러 보기. 값이 null 이면 그 조건은 보지 않는다 */
export interface TaskFilter {
  /** 이 칩 가운데 하나라도 붙은 것만. 비어 있으면 전부 */
  chipIds: readonly number[];
  /** "task" 또는 "event" */
  kind: string | null;
  /** 끝낸 것은 빼고 보기 (사이드바 「미완료」) */
  hideDone: boolean;
}

/** 걸러 보기 조건(칩 · 분류 · 미완료)에 맞는 것만 */
export const filterTasks = <T extends TaskLike>(tasks: T[], f: TaskFilter): T[] =>
  tasks.filter(
    (t) => (f.chipIds.length === 0 || t.chipIds.some((id) => f.chipIds.includes(id))) && (f.kind === null || t.kind === f.kind) && !(f.hideDone && isDone(t)),
  );

/** 달력에 막대로 그릴 것: 날짜가 있는 것 */
export const calendarItems = <T extends TaskLike>(tasks: T[]): T[] => tasks.filter((t) => t.start !== "");

export interface DaySummary<T> {
  events: T[];
  /** 기한이 지난 업무. 오늘을 볼 때만 채운다 */
  overdue: T[];
  todo: T[];
  done: T[];
}

/** 고른 날짜의 정리: 일정, 기한 지남, 할 일, 완료. 각 묶음은 달력과 같은 순서(calendarOrder)다 */
export function summarizeDay<T extends TaskLike>(tasks: T[], day: ISODate, today: ISODate): DaySummary<T> {
  const on = (t: T) => isActiveOn(t, day);
  const work = tasks.filter((t) => !isEvent(t));
  return {
    events: tasks.filter((t) => isEvent(t) && on(t)).sort(calendarOrder),
    overdue: day === today ? work.filter((t) => !isDone(t) && t.due !== "" && t.due < day).sort(calendarOrder) : [],
    todo: work.filter((t) => !isDone(t) && on(t)).sort(calendarOrder),
    // 날짜가 있는 업무는 일찍 끝내도 제 날짜에만 나온다. 날짜 미정이던 업무는 걸칠 날이 없으므로 끝낸 날에 보여 준다.
    done: tasks.filter((t) => isDone(t) && (t.start === "" ? t.doneAt === day : on(t))).sort(calendarOrder),
  };
}

/** 날짜 미정: 날짜가 없고 아직 끝내지 않은 업무 */
export const undatedTasks = <T extends TaskLike>(tasks: T[]): T[] =>
  tasks.filter((t) => t.start === "" && !isDone(t)).sort(byImportance);

/** 제목으로 찾는다 (대소문자 무시). 찾는 말이 비어 있으면 결과도 비어 있다. */
export function searchTasks<T extends TaskLike>(tasks: T[], query: string, limit = 7): T[] {
  const q = query.trim().toLowerCase();
  return q ? tasks.filter((t) => t.title.toLowerCase().includes(q)).slice(0, limit) : [];
}

/** 체크리스트 진행: 끝낸 수, 전체 수, 백분율 */
export function checkProgress(t: TaskLike): { done: number; total: number; percent: number } {
  const done = t.checks.filter((c) => c.done).length;
  const total = t.checks.length;
  return { done, total, percent: total ? Math.round((done / total) * 100) : 0 };
}

/** 기한이 며칠 지났는지. 끝냈거나 일정이거나 기한 전이면 0 */
export const lateDays = (t: TaskLike, today: ISODate): number =>
  isDone(t) || isEvent(t) || t.due === "" || t.due >= today ? 0 : diffDays(t.due, today);

/** 목록 한 줄의 오른쪽에 적는 짧은 글. late 는 기한이 지났다는 뜻이다. */
export function rowNote(t: TaskLike, today: ISODate): { text: string; late: boolean } {
  if (isDone(t)) return { text: "", late: false };
  const late = lateDays(t, today);
  if (late) return { text: `${late}일 지남`, late: true };
  if (t.start !== "" && t.start !== t.due) return { text: `~${md(t.due)}`, late: false };
  const { done, total } = checkProgress(t);
  return { text: total ? `${done}/${total}` : "", late: false };
}

/** 기간을 짧게 적는다: "12/4 금", "12/3~12/8". 날짜 미정이면 빈 글자 */
export const periodLabel = (t: DateRange): string =>
  t.start === "" ? "" : t.start === t.due ? `${md(t.start)} ${weekdayName(t.start)}` : `${md(t.start)}~${md(t.due)}`;

/**
 * 막대를 끌어 옮겼을 때의 새 기간. 길이는 그대로 두고, 잡은 칸이 놓은 날짜에 오게 한다.
 * grab 은 잡은 칸이 시작일에서 며칠째인지(0부터)이다. 날짜 미정 업무를 놓으면 그날 하루짜리가 된다.
 */
export function movedRange(t: DateRange, grab: number, dropDate: ISODate): DateRange {
  const start = addDays(dropDate, -grab);
  return { start, due: addDays(start, t.start === "" ? 0 : diffDays(t.start, t.due)) };
}

/** 막대의 한쪽 끝을 date 까지 끌었을 때의 새 기간. 반대쪽 끝을 넘어가지 않는다. */
export function resizedRange(t: DateRange, edge: "start" | "due", date: ISODate): DateRange {
  return edge === "due" ? { start: t.start, due: date < t.start ? t.start : date } : { start: date > t.due ? t.due : date, due: t.due };
}

/** "HH:MM" 을 자정부터의 분으로 */
export const toMinutes = (hm: string) => Number(hm.slice(0, 2)) * 60 + Number(hm.slice(3, 5));
const fromMinutes = (n: number) => `${String(Math.floor(n / 60)).padStart(2, "0")}:${String(n % 60).padStart(2, "0")}`;
/** 길이를 지켜 옮긴 종료 시각이 하루를 넘을 때 멈추는 시각 */
const LAST_SLOT = toMinutes("23:55");
/** 시간 목록의 한 칸(분) */
const SLOT_MINUTES = 30;

/** 시간 목록에 늘어놓을 30분 단위 시각들. after 를 주면 그보다 늦은 시각만 준다 (하루짜리 업무의 종료 시각). */
export function timeSlots(after = ""): string[] {
  const from = after === "" ? 0 : (Math.floor(toMinutes(after) / SLOT_MINUTES) + 1) * SLOT_MINUTES;
  return Array.from({ length: Math.max(0, Math.ceil((24 * 60 - from) / SLOT_MINUTES)) }, (_, i) => fromMinutes(from + i * SLOT_MINUTES));
}

/** time 이 든 목록 칸의 시각. 예: "14:10" -> "14:00" (목록을 그 칸까지 스크롤할 때 쓴다) */
export const slotOf = (time: string): string => fromMinutes(Math.floor(toMinutes(time) / SLOT_MINUTES) * SLOT_MINUTES);

/**
 * 직접 적은 시각을 "HH:MM" 으로 읽는다: "14:10", "1410", "910", "14"(정각). 시각이 아니면 null.
 */
export function readTime(raw: string): string | null {
  const m = /^(\d{1,2})(?::?(\d{2}))?$/.exec(raw.trim());
  if (!m) return null;
  const hour = Number(m[1]);
  const minute = Number(m[2] ?? 0);
  return hour <= 23 && minute <= 59 ? fromMinutes(hour * 60 + minute) : null;
}

/**
 * 길이를 짧게 적는다: "30분", "1시간", "1.5시간".
 * 시간 목록이 30분 단위라 거의 늘 이 셋 가운데 하나다. 시작 시각을 직접 적어 30분 단위가 아니면 "1시간 20분" 으로 풀어 적는다.
 */
export function durationLabel(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (!hours) return `${rest}분`;
  if (rest === 30) return `${hours}.5시간`;
  return rest ? `${hours}시간 ${rest}분` : `${hours}시간`;
}

/**
 * 하루짜리 업무의 시작 시각을 바꿀 때의 새 종료 시각 ("HH:MM", 없으면 빈 글자).
 * 원래 길이를 지켜 함께 옮기고, 하루를 넘으면 23:55 에서 멈춘다.
 * 원래 시작 시각이 없거나 거꾸로 되어 있어 길이를 모르면, 새 시작보다 이를 때만 지운다.
 */
export function shiftedEndTime(oldStart: string, oldEnd: string, newStart: string): string {
  if (oldEnd === "" || newStart === "") return oldEnd;
  if (oldStart !== "" && oldEnd >= oldStart) return fromMinutes(Math.min(LAST_SLOT, toMinutes(newStart) + toMinutes(oldEnd) - toMinutes(oldStart)));
  return oldEnd >= newStart ? oldEnd : "";
}

/**
 * 날짜 칸 하나를 고쳤을 때의 새 기간.
 * 비우면 날짜 미정이 되고, 반대쪽이 비어 있거나 앞뒤가 뒤집히면 그날 하루짜리가 된다.
 */
export function editedRange(t: DateRange, field: "start" | "due", value: ISODate | ""): DateRange {
  if (value === "") return { start: "", due: "" };
  const next = { ...t, [field]: value };
  return next.start === "" || next.due === "" || next.start > next.due ? { start: value, due: value } : next;
}

/** 항목 알림(분): REMIND_OFF 면 알리지 않고, 0 이면 정시, N 이면 N분 전이다. 가장 이른 것은 30일 전이다 (internal/domain/remind.go) */
export const REMIND_OFF = -1;
const DAY_MINUTES = 24 * 60;
export const MAX_REMIND = 30 * DAY_MINUTES;
/** 알림 목록의 고정 항목 */
export const REMIND_PRESETS = [REMIND_OFF, 0, 5, 30, 60, DAY_MINUTES];
/** 알림 직접 설정의 단위(분) */
export const REMIND_UNITS = [
  { value: 1, label: "분" },
  { value: 60, label: "시간" },
  { value: DAY_MINUTES, label: "일" },
];

/** 알림 값을 「30분 전」 「2시간 전」 「하루 전」처럼 적는다 */
export function remindLabel(minutes: number): string {
  if (minutes < 0) return "안 함";
  if (minutes === 0) return "정시";
  if (minutes === DAY_MINUTES) return "하루 전";
  if (minutes % DAY_MINUTES === 0) return `${minutes / DAY_MINUTES}일 전`;
  if (minutes % 60 === 0) return `${minutes / 60}시간 전`;
  return `${minutes}분 전`;
}

/** 직접 설정한 알림(숫자 × 단위)을 분으로 바꾼다. 1 보다 작거나 정수가 아니거나 30일을 넘으면 null */
export function customRemind(amount: number | null, unit: number): number | null {
  if (amount === null || !Number.isInteger(amount) || amount < 1 || amount * unit > MAX_REMIND) return null;
  return amount * unit;
}
