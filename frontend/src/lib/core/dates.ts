// 날짜 계산. 날짜는 모두 'YYYY-MM-DD' 글자로 다룬다 (글자끼리 크기 비교가 곧 날짜 비교).
// 이 폴더(core)의 함수는 화면 틀도 Go 도 모르는 순수 함수다.

export type ISODate = string;

/** 주 시작 요일: 0 = 일요일, 1 = 월요일 */
export type WeekFirst = 0 | 1;

export const WEEKDAYS = "일월화수목금토";

const pad2 = (n: number) => String(n).padStart(2, "0");

export const fmt = (d: Date): ISODate => `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;

export function toDate(s: ISODate): Date {
  const [y = 1970, m = 1, d = 1] = s.split("-").map(Number);
  return new Date(y, m - 1, d);
}

export const today = (): ISODate => fmt(new Date());

export function addDays(s: ISODate, n: number): ISODate {
  const d = toDate(s);
  d.setDate(d.getDate() + n);
  return fmt(d);
}

/** b 가 a 보다 며칠 뒤인지 */
export const diffDays = (a: ISODate, b: ISODate): number => dayNumber(b) - dayNumber(a);

/** 1970-01-01 부터 며칠째인지. 달력 배치가 막대마다 부르므로 Date 를 만들지 않고 숫자로 계산한다 (UTC 라 서머타임이 끼지 않는다) */
const dayNumber = (s: ISODate): number => Date.UTC(+s.slice(0, 4), +s.slice(5, 7) - 1, +s.slice(8, 10)) / 864e5;

/** 요일 번호: 0 = 일 … 6 = 토 */
export const weekday = (s: ISODate): number => toDate(s).getDay();

/** 그 주의 몇 번째 칸인지 (0~6) */
export const dow = (s: ISODate, weekFirst: WeekFirst): number => (weekday(s) - weekFirst + 7) % 7;

export const weekStart = (s: ISODate, weekFirst: WeekFirst): ISODate => addDays(s, -dow(s, weekFirst));


export const weekdayName = (s: ISODate): string => WEEKDAYS[weekday(s)] ?? "";

/** 예: 12/4 */
export function md(s: ISODate): string {
  const d = toDate(s);
  return `${d.getMonth() + 1}/${d.getDate()}`;
}

/** 예: 12/4 (금) */
export const mdw = (s: ISODate): string => `${md(s)} (${weekdayName(s)})`;

/** 그 달의 1일 */
export const monthStart = (s: ISODate): ISODate => `${s.slice(0, 8)}01`;

export function addMonths(s: ISODate, n: number): ISODate {
  const d = toDate(monthStart(s));
  d.setMonth(d.getMonth() + n);
  return fmt(d);
}

/** 달력에 그릴 주들의 시작일. 그 달의 1일이 든 주부터 말일이 든 주까지 */
export function monthWeeks(month: ISODate, weekFirst: WeekFirst): ISODate[] {
  const first = monthStart(month);
  const d = toDate(first);
  const last = fmt(new Date(d.getFullYear(), d.getMonth() + 1, 0));
  const start = weekStart(first, weekFirst);
  const count = Math.ceil((diffDays(start, last) + 1) / 7);
  return Array.from({ length: count }, (_, i) => addDays(start, i * 7));
}

/** 한 주의 요일 머리글 순서. 예: 일요일 시작이면 [0,1,2,3,4,5,6] */
export const weekdayOrder = (weekFirst: WeekFirst): number[] =>
  Array.from({ length: 7 }, (_, i) => (i + weekFirst) % 7);

/**
 * 시각(RFC3339)을 오늘 기준으로 짧게 적는다: "오늘 18:00", "어제 18:00", "11/28 18:00".
 * 읽을 수 없는 값이면 빈 글자를 돌려준다.
 */
export function dayAndTime(at: string, today: ISODate): string {
  const when = new Date(at);
  if (Number.isNaN(when.getTime())) return "";
  const day = fmt(when);
  const label = day === today ? "오늘" : day === addDays(today, -1) ? "어제" : md(day);
  return `${label} ${pad2(when.getHours())}:${pad2(when.getMinutes())}`;
}

/** 파일 이름에 넣는 날짜: 2026-12-01 → 261201 */
export const yymmdd = (s: ISODate): string => s.slice(2).replaceAll("-", "");
