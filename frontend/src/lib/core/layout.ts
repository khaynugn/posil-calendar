import { addDays, diffDays, type ISODate } from "./dates";

/** 달력에 막대로 그릴 수 있는 것: 번호와 기간만 있으면 된다. */
export interface Span {
  id: number;
  start: ISODate;
  due: ISODate;
  /** 시작일의 시작 시각 "HH:MM". 없으면 빈 글자 */
  time?: string;
  /** 반복의 예정 건 (repeat.ts). 줄이 모자라면 실제 업무에 먼저 자리를 준다 */
  planned?: boolean;
}

/** 한 주 안에서 막대 하나가 차지하는 자리 */
export interface Segment<T extends Span> {
  item: T;
  /** 시작 칸 (0~6) */
  col: number;
  /** 칸 수 */
  span: number;
  /** 위에서 몇 번째 줄인지 (0부터) */
  lane: number;
  /** 앞 주에서 이어짐 */
  contL: boolean;
  /** 다음 주로 이어짐 */
  contR: boolean;
}

const compare = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);

/**
 * 달력과 오른쪽 칸이 함께 쓰는 순서.
 * 실제 업무가 반복의 예정 건보다 앞선다 (줄이 모자라 "+N" 으로 접히는 것은 예정 건부터).
 * 그다음은 먼저 시작한 것. 같은 날 시작했으면 시각이 있는 것을 시각순으로 먼저, 시각이 없는 것은 그 뒤에 등록순(번호순)으로 둔다.
 */
export const calendarOrder = (a: Span, b: Span): number =>
  Number(a.planned ?? false) - Number(b.planned ?? false) ||
  compare(a.start || "~", b.start || "~") || // 날짜 미정(달력에 없음)은 뒤로
  compare(a.time || "~", b.time || "~") ||
  a.id - b.id;

/**
 * 한 주에 걸치는 항목들이 서로 겹치지 않게 줄을 배정한다. calendarOrder 순서로 비어 있는 가장 위 줄을 받는다.
 */
export function layoutWeek<T extends Span>(items: T[], ws: ISODate): Segment<T>[] {
  const we = addDays(ws, 6);
  const laneEnds: number[] = [];
  return items
    .filter((t) => t.start !== "" && t.start <= we && t.due >= ws)
    .sort(calendarOrder)
    .map((item) => {
      const col = Math.max(0, diffDays(ws, item.start));
      const end = Math.min(6, diffDays(ws, item.due));
      let lane = laneEnds.findIndex((laneEnd) => laneEnd < col);
      if (lane < 0) lane = laneEnds.length;
      laneEnds[lane] = end;
      return { item, col, span: end - col + 1, lane, contL: item.start < ws, contR: item.due > we };
    });
}

/**
 * 그 주의 달력 칸에 그려진 위에서 아래 순서로 정렬하는 비교 함수를 만든다. 오른쪽 칸 목록을 달력 칸과 같은 순서로 두는 데 쓴다.
 * 여러 날 막대가 남긴 빈 줄에 나중 것이 들어가기도 해서, calendarOrder 만으로는 칸에 보이는 순서와 어긋날 수 있다.
 * items 는 달력이 그 주에 그리는 것과 같은 목록이어야 한다. 달력에 없는 것은 뒤로 가고 그 안에서는 calendarOrder 를 따른다.
 */
export function laneOrder<T extends Span>(items: T[], ws: ISODate, key: (t: T) => string): (a: T, b: T) => number {
  const lanes = new Map(layoutWeek(items, ws).map((s) => [key(s.item), s.lane]));
  const laneOf = (t: T) => lanes.get(key(t)) ?? Number.MAX_SAFE_INTEGER;
  return (a, b) => laneOf(a) - laneOf(b) || calendarOrder(a, b);
}

/** 그 날짜가 기간 안에 드는지 */
export function isActiveOn(item: Span, d: ISODate): boolean {
  return item.start !== "" && item.start <= d && d <= item.due;
}

/**
 * 줄바꿈되는 알약 줄을 rows 줄로 접을 때 앞에서 몇 개를 보여 줄지 센다 (상세의 태그 줄).
 * 꼬리(tail, 「+ 새 태그」)까지 rows 줄에 다 들어가면 전부, 아니면 접힌 꼬리(foldedTail, 「+N개」 와 「+ 새 태그」)가 마지막 줄 끝에 들어가는 만큼.
 * widths 는 알약마다의 너비, gap 은 알약 사이 간격, rowWidth 는 줄 너비(px).
 */
export function foldedCount(widths: number[], rowWidth: number, gap: number, rows: number, tail: number, foldedTail: number): number {
  const fits = (n: number, end: number) => {
    let row = 1;
    let x = 0;
    for (const w of [...widths.slice(0, n), end]) {
      if (x > 0 && x + gap + w > rowWidth) {
        row++;
        x = w;
      } else x += (x > 0 ? gap : 0) + w;
    }
    return row <= rows;
  };
  if (fits(widths.length, tail)) return widths.length;
  let n = widths.length - 1;
  while (n > 0 && !fits(n, foldedTail)) n--;
  return n;
}
