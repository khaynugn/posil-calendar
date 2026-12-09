// 반복의 펼치기. 저장되는 것은 반복의 원본(규칙) 한 줄과, 고친 날짜마다 생기는 예외 건이다 (internal/domain/repeat.go).
// 화면은 원본에서 반복 날짜를 계산해 그 날짜마다 같은 건(planned)을 그린다. 예외 건은 평범한 업무로 그려진다.
// 날짜 규칙은 Go 의 OccurrenceStarts 와 같아야 한다. 두 쪽 테스트가 internal/domain/testdata/repeat_cases.json 을 함께 읽는다.
import { addDays, diffDays, fmt, toDate, type ISODate } from "./dates";
import { isDone, isEvent, type TaskLike } from "./tasks";

/** 펼치기에 필요한 원본의 모양 */
export interface SeriesLike {
  id: number;
  start: ISODate | "";
  due: ISODate | "";
  repeat: string;
  /** 예외 건이면 원본 번호, 아니면 0 */
  seriesId: number;
  /** 예외 건이 원래 있던 반복 날짜 */
  seriesDate: string;
  /** 마지막 반복 날짜. 빈 글자면 끝없음 */
  repeatUntil: string;
  /** 지운 반복 날짜들 */
  skips: string[];
}

/** 잘못된 값으로 끝없이 돌지 않게 하는 한도 (매일 반복 기준 13년 남짓). Go 와 같다 */
const LIMIT = 5000;

/** 반복의 원본인지 (원본은 화면에 직접 그리지 않고 펼쳐서 그린다) */
export const isSeries = (t: Pick<SeriesLike, "repeat" | "seriesId">): boolean => t.repeat !== "" && t.seriesId === 0;

/** n 달 뒤의 같은 날. 그 달에 없는 날이면 말일로 당기고, keepLastDay 면 말일에서 시작한 것을 말일로 둔다 (Go addMonths 와 같다) */
function addMonthsSameDay(from: ISODate, n: number, keepLastDay: boolean): ISODate {
  const d = toDate(from);
  const target = new Date(d.getFullYear(), d.getMonth() + n, 1);
  const lastDay = new Date(target.getFullYear(), target.getMonth() + 1, 0).getDate();
  const fromIsLastDay = keepLastDay && new Date(d.getFullYear(), d.getMonth(), d.getDate() + 1).getMonth() !== d.getMonth();
  const day = fromIsLastDay || d.getDate() > lastDay ? lastDay : d.getDate();
  return fmt(new Date(target.getFullYear(), target.getMonth(), day));
}

/** 첫 날짜에서 step 번째 반복 날짜 (매일은 쉬는 날을 거르기 전). 모르는 주기면 null */
function repeatDate(anchor: ISODate, repeat: string, step: number): ISODate | null {
  if (repeat === "daily") return addDays(anchor, step);
  if (repeat === "weekly") return addDays(anchor, 7 * step);
  if (repeat === "monthly") return addMonthsSameDay(anchor, step, true);
  if (repeat === "yearly") return addMonthsSameDay(anchor, 12 * step, false);
  return null;
}

/**
 * 원본의 반복 날짜(시작일)를 차례로 낸다. 지운 날짜(skips)는 빼고, 매일은 쉬는 날을 건너뛰되 첫 날짜는 넣는다.
 * 끝(repeatUntil)이 없으면 LIMIT 까지 이어지므로 부르는 쪽이 필요한 만큼만 받고 멈춘다.
 */
function* occurrenceDates(s: SeriesLike, isOff: (d: ISODate) => boolean): Generator<ISODate> {
  if (!isSeries(s) || s.start === "" || s.due === "") return;
  const skipped = new Set(s.skips);
  for (let step = 0; step <= LIMIT; step++) {
    const date = repeatDate(s.start, s.repeat, step);
    if (date === null || (s.repeatUntil !== "" && date > s.repeatUntil)) return;
    if (step > 0 && s.repeat === "daily" && isOff(date)) continue;
    if (!skipped.has(date)) yield date;
  }
}

/** 원본의 반복 날짜 가운데 기간이 from ~ to 에 걸치는 것들의 시작일. taken(예외 건이 있는 날짜)은 뺀다. */
export function occurrenceStarts(s: SeriesLike, from: ISODate, to: ISODate, taken: ReadonlySet<string>, isOff: (d: ISODate) => boolean): ISODate[] {
  const length = s.start === "" || s.due === "" ? 0 : diffDays(s.start, s.due);
  const out: ISODate[] = [];
  for (const date of occurrenceDates(s, isOff)) {
    if (date > to) break;
    if (addDays(date, length) >= from && !taken.has(date)) out.push(date);
  }
  return out;
}

/** 화면에 그리는 반복 날짜: 원본을 복사해 날짜를 바꾸고 상태를 처음으로 돌린 것. planned 로 실제 업무와 가른다 */
export type Planned<T> = T & { planned: true };

/** 펼친 건이 원본에서 가져오지 않는 값들 (그 날짜에 아직 아무것도 하지 않은 모양) */
interface Fresh {
  status: string;
  doneAt: string;
  holdReason: string;
  logs: unknown[];
}

/**
 * 원본들(series)을 from ~ to 의 반복 날짜로 펼친다. tasks 는 예외 건을 찾는 데 쓰는 실제 업무 목록이다.
 * 펼친 건의 번호는 원본 번호이고, seriesDate 에 그 반복 날짜를 적는다 (열면 actions.realize 가 예외 건으로 바꾼다).
 */
export function expandSeries<T extends SeriesLike & Fresh>(
  series: T[],
  tasks: Pick<SeriesLike, "seriesId" | "seriesDate">[],
  from: ISODate,
  to: ISODate,
  isOff: (d: ISODate) => boolean,
): Planned<T>[] {
  const taken = new Map<number, Set<string>>();
  for (const t of tasks) {
    if (t.seriesId !== 0) taken.set(t.seriesId, (taken.get(t.seriesId) ?? new Set()).add(t.seriesDate));
  }
  return series.flatMap((s) =>
    occurrenceStarts(s, from, to, taken.get(s.id) ?? new Set(), isOff).map(
      // 원본의 상태는 늘 대기이고 메모가 없다 (Go StartSeries). 그래도 펼친 건은 그 날짜의 처음 모양으로 적어 둔다.
      (start) =>
        ({
          ...s,
          start,
          due: addDays(start, diffDays(s.start, s.due)),
          seriesDate: start,
          status: "todo",
          doneAt: "",
          holdReason: "",
          logs: [],
          planned: true,
        }) as Planned<T>,
    ),
  );
}

export const isPlanned = <T extends object>(t: T): t is Planned<T> => (t as { planned?: boolean }).planned === true;

/** 화면 목록의 구분 키. 펼친 건은 원본 번호를 함께 쓰므로 날짜를 붙인다 */
export const itemKey = (t: { id: number; start: string; planned?: boolean }): string => (t.planned ? `${t.id}@${t.start}` : String(t.id));

/** 검색 · 개수 계산에 필요한 모양 */
type RepeatTask = TaskLike & SeriesLike & Fresh;

/**
 * 검색할 목록. 평범한 업무 · 일정은 그대로, 반복은 하나에 한 건만 넣는다.
 * 그 한 건은 처음 등록한 날짜의 건이고, 그 날짜를 지웠으면 남은 날짜 가운데 가장 이른 날짜의 건이다
 * (그 날짜를 고친 적이 있으면 예외 건, 아니면 펼친 건). 반복의 다른 날짜 건은 넣지 않는다.
 */
export function searchItems<T extends RepeatTask>(tasks: T[], series: T[], isOff: (d: ISODate) => boolean): (T | Planned<T>)[] {
  const seriesIds = new Set(series.map((s) => s.id));
  const items: (T | Planned<T>)[] = tasks.filter((t) => !seriesIds.has(t.seriesId));
  for (const s of series) {
    const first = occurrenceDates(s, isOff).next();
    if (first.done) continue;
    const date = first.value;
    const item = tasks.find((t) => t.seriesId === s.id && t.seriesDate === date) ?? expandSeries([s], [], date, date, isOff).find((p) => p.start === date);
    if (item) items.push(item);
  }
  return items;
}

/** 왼쪽 메뉴에 적는 수 */
export interface OpenCounts {
  /** 끝나지 않은 업무 */
  tasks: number;
  /** 오늘부터 남은 일정 */
  events: number;
  /** 칩마다 끝나지 않은 업무 수 (일정은 끝내는 것이 아니라서 세지 않는다) */
  byChip: Map<number, number>;
}

/**
 * 왼쪽 메뉴의 업무 · 일정 · 칩 개수. 업무는 끝나지 않은 수, 일정은 오늘부터 남은 수다.
 * 반복은 오늘 이후로 남은 날짜가 있으면 하나당 1건으로 센다. 그 반복의 예외 건은 지난 날짜에 끝내지 못한 업무만 따로 센다
 * (밀린 일이 반복 1건에 가려지지 않게).
 */
export function openCounts<T extends RepeatTask>(tasks: T[], series: T[], today: ISODate, isOff: (d: ISODate) => boolean): OpenCounts {
  const counts: OpenCounts = { tasks: 0, events: 0, byChip: new Map() };
  const addTask = (t: TaskLike) => {
    counts.tasks++;
    for (const id of t.chipIds) counts.byChip.set(id, (counts.byChip.get(id) ?? 0) + 1);
  };
  const seriesIds = new Set(series.map((s) => s.id));
  /** 반복 날짜마다 이미 끝낸 예외 건 ("원본번호@날짜") */
  const doneDates = new Set<string>();
  for (const t of tasks) {
    const inSeries = seriesIds.has(t.seriesId);
    if (inSeries && isDone(t)) doneDates.add(`${t.seriesId}@${t.seriesDate}`);
    if (isEvent(t)) {
      if (!inSeries && t.due >= today) counts.events++;
    } else if (!isDone(t) && (!inSeries || (t.due !== "" && t.due < today))) addTask(t);
  }
  for (const s of series) {
    // 오늘 이후에 걸친 날짜 가운데 아직 끝내지 않은 날짜가 있으면 남은 반복이다 (일정은 끝내는 것이 아니라 날짜만 본다)
    const length = diffDays(s.start || today, s.due || today);
    let alive = false;
    for (const date of occurrenceDates(s, isOff)) {
      if (addDays(date, length) >= today && (isEvent(s) || !doneDates.has(`${s.id}@${date}`))) {
        alive = true;
        break;
      }
    }
    if (!alive) continue;
    if (isEvent(s)) counts.events++;
    else addTask(s);
  }
  return counts;
}
