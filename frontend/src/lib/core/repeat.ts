// 반복 업무의 예정 미리보기. 저장되는 것은 반복의 "지금 건" 하나뿐이고(internal/domain/repeat.go),
// 그다음 건들은 여기서 계산해 화면에 흐리게만 그린다.
// 다음 날짜 규칙은 Go 의 nextRepeatDate 와 같아야 한다. 두 쪽 테스트가 internal/domain/testdata/repeat_cases.json 을 함께 읽는다.
import { addDays, diffDays, fmt, toDate, type ISODate } from "./dates";
import type { DateRange } from "./tasks";

export interface Repeating {
  start: ISODate | "";
  due: ISODate | "";
  repeat: string;
}

/** 예정 건의 기간 */
export interface Occurrence {
  start: ISODate;
  due: ISODate;
}

/** 잘못된 값으로 끝없이 돌지 않게 하는 한도 (매일 반복 기준 13년 남짓). Go 와 같다 */
const LIMIT = 5000;

/** n 달 뒤의 같은 날. 그 달에 없는 날이면 말일로 당기고, keepLastDay 면 말일에서 시작한 것을 말일로 둔다 (Go addMonths 와 같다) */
function addMonthsSameDay(from: ISODate, n: number, keepLastDay: boolean): ISODate {
  const d = toDate(from);
  const target = new Date(d.getFullYear(), d.getMonth() + n, 1);
  const lastDay = new Date(target.getFullYear(), target.getMonth() + 1, 0).getDate();
  const fromIsLastDay = keepLastDay && new Date(d.getFullYear(), d.getMonth(), d.getDate() + 1).getMonth() !== d.getMonth();
  const day = fromIsLastDay || d.getDate() > lastDay ? lastDay : d.getDate();
  return fmt(new Date(target.getFullYear(), target.getMonth(), day));
}

/** from 다음의 반복 날짜 중 earliest 이상인 첫 날짜. 매일 반복은 쉬는 날을 건너뛴다. 없으면 null */
export function nextRepeatDate(from: ISODate, repeat: string, earliest: ISODate, isOff: (d: ISODate) => boolean): ISODate | null {
  for (let step = 1; step <= LIMIT; step++) {
    let day: ISODate;
    if (repeat === "daily") day = addDays(from, step);
    else if (repeat === "weekly") day = addDays(from, 7 * step);
    else if (repeat === "monthly") day = addMonthsSameDay(from, step, true);
    else if (repeat === "yearly") day = addMonthsSameDay(from, 12 * step, false);
    else return null;
    if (day < earliest || (repeat === "daily" && isOff(day))) continue;
    return day;
  }
  return null;
}

/** 이 건 다음에 올 건. 다음 건은 today 이후이면서 이 건의 마감 뒤에 시작하고, 기간의 길이는 그대로다 (Go NextOccurrence 와 같다) */
export function nextOccurrence(t: Repeating, today: ISODate, isOff: (d: ISODate) => boolean): Occurrence | null {
  if (t.repeat === "" || t.start === "" || t.due === "") return null;
  const after = addDays(t.due, 1);
  const start = nextRepeatDate(t.start, t.repeat, today > after ? today : after, isOff);
  return start === null ? null : { start, due: addDays(start, diffDays(t.start, t.due)) };
}

/**
 * from ~ to 기간에 걸치는 예정 건들. 지금 건 다음 건부터 차례로 이어 계산한다
 * (실제로도 건이 하나씩 이어 생기므로, 매월 1/31 반복은 2/28 다음 3/31 이 된다).
 */
export function occurrencesBetween(t: Repeating, today: ISODate, from: ISODate, to: ISODate, isOff: (d: ISODate) => boolean): Occurrence[] {
  const out: Occurrence[] = [];
  let next = nextOccurrence(t, today, isOff);
  for (let i = 0; next !== null && next.start <= to && i < LIMIT; i++) {
    if (next.due >= from) out.push(next);
    next = nextOccurrence({ ...next, repeat: t.repeat }, next.start, isOff);
  }
  return out;
}

/** 화면에 그리는 예정 건: 반복의 지금 건을 복사하고 기간만 바꾼 것. planned 로 진짜 업무와 가른다 */
export type Planned<T> = T & { planned: true };

/** 업무 목록에서 반복이 켜진 건마다 from ~ to 의 예정 건을 만든다 */
export function plannedBetween<T extends Repeating & DateRange>(
  tasks: T[],
  today: ISODate,
  from: ISODate,
  to: ISODate,
  isOff: (d: ISODate) => boolean,
): Planned<T>[] {
  return tasks.flatMap((t) => occurrencesBetween(t, today, from, to, isOff).map((o) => ({ ...t, ...o, planned: true as const })));
}

export const isPlanned = <T extends object>(t: T): t is Planned<T> => (t as { planned?: boolean }).planned === true;

/** 화면 목록의 구분 키. 예정 건은 원래 업무와 번호가 같으므로 날짜를 붙인다 */
export const itemKey = (t: { id: number; start: string; planned?: boolean }): string => (t.planned ? `${t.id}@${t.start}` : String(t.id));
