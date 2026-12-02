import { addDays, diffDays, type ISODate } from "./dates";

/** 달력에 막대로 그릴 수 있는 것: 번호와 기간만 있으면 된다. */
export interface Span {
  id: number;
  start: ISODate;
  due: ISODate;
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
 * 한 주에 걸치는 항목들이 서로 겹치지 않게 줄을 배정한다.
 * 실제 업무가 반복의 예정 건보다 먼저 줄을 받는다 (줄이 모자라 "+N" 으로 접히는 것은 예정 건부터).
 * 그다음은 먼저 시작한 것, 같으면 더 긴 것이 위로 간다.
 */
export function layoutWeek<T extends Span>(items: T[], ws: ISODate): Segment<T>[] {
  const we = addDays(ws, 6);
  const laneEnds: number[] = [];
  return items
    .filter((t) => t.start !== "" && t.start <= we && t.due >= ws)
    .sort((a, b) => Number(a.planned ?? false) - Number(b.planned ?? false) || compare(a.start, b.start) || diffDays(b.start, b.due) - diffDays(a.start, a.due) || a.id - b.id)
    .map((item) => {
      const col = Math.max(0, diffDays(ws, item.start));
      const end = Math.min(6, diffDays(ws, item.due));
      let lane = laneEnds.findIndex((laneEnd) => laneEnd < col);
      if (lane < 0) lane = laneEnds.length;
      laneEnds[lane] = end;
      return { item, col, span: end - col + 1, lane, contL: item.start < ws, contR: item.due > we };
    });
}

/** 칠할 덩어리: [시작 칸, 칸 수] */
export type Run = [col: number, length: number];

/**
 * 한 주 조각을 쉬는 날을 뺀 덩어리로 나눈다.
 * 시작일 · 마감일은 쉬는 날이어도 칠한다 (사용자가 직접 그날로 잡은 것이므로).
 */
export function runsOf<T extends Span>(seg: Segment<T>, ws: ISODate, isOff: (d: ISODate) => boolean): Run[] {
  const runs: Run[] = [];
  for (let col = seg.col; col < seg.col + seg.span; col++) {
    const d = addDays(ws, col);
    if (isOff(d) && d !== seg.item.start && d !== seg.item.due) continue;
    const last = runs[runs.length - 1];
    if (last && last[0] + last[1] === col) last[1]++;
    else runs.push([col, 1]);
  }
  return runs;
}

/** 그 날짜에 막대가 칠해지는지 (기간 안이고, 건너뛰는 쉬는 날이 아닌지) */
export function isActiveOn(item: Span, d: ISODate, isOff: (d: ISODate) => boolean): boolean {
  if (item.start === "" || item.start > d || item.due < d) return false;
  return !isOff(d) || d === item.start || d === item.due;
}
