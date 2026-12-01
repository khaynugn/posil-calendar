// 달력 한 주를 그리기 위한 계산. 화면 조각(WeekRow · TaskBar)은 이 결과를 그리기만 한다.
import { addDays, type ISODate } from "$lib/core/dates";
import { isActiveOn, layoutWeek, runsOf, type Span } from "$lib/core/layout";

/** 막대 치수(px). CSS 에는 MonthGrid 가 변수로 넘겨준다. */
export const BAR = { top: 40, height: 26, gap: 3 } as const;

/** 실제로 칠해지는 막대 한 덩어리 */
export interface Piece<T extends Span> {
  item: T;
  col: number;
  len: number;
  lane: number;
  /** 그 주에서 이 항목의 첫 덩어리. 제목은 여기에만 적는다. */
  lead: boolean;
  /** 항목의 시작일 · 마감일이 이 덩어리에 들어 있는지 */
  startsHere: boolean;
  endsHere: boolean;
  /** 앞 · 뒤 주와 바로 붙어 이어져서 그쪽 모서리를 둥글리지 않는다. */
  flatLeft: boolean;
  flatRight: boolean;
}

/** 쉬는 날을 건너뛴 덩어리들을 잇는 가는 선 */
export interface Connector<T extends Span> {
  item: T;
  col: number;
  span: number;
  lane: number;
  flatLeft: boolean;
  flatRight: boolean;
}

export interface DayCell {
  date: ISODate;
  /** 줄이 모자라 그리지 못한 항목 수 ("+N" 으로 표시) */
  hidden: number;
}

export interface WeekModel<T extends Span> {
  ws: ISODate;
  days: DayCell[];
  pieces: Piece<T>[];
  connectors: Connector<T>[];
}

export function buildWeek<T extends Span>(items: T[], ws: ISODate, maxLanes: number, isOff: (d: ISODate) => boolean): WeekModel<T> {
  const days: DayCell[] = Array.from({ length: 7 }, (_, col) => ({ date: addDays(ws, col), hidden: 0 }));
  const pieces: Piece<T>[] = [];
  const connectors: Connector<T>[] = [];

  for (const seg of layoutWeek(items, ws)) {
    if (seg.lane >= maxLanes) {
      for (const day of days.slice(seg.col, seg.col + seg.span)) {
        if (isActiveOn(seg.item, day.date, isOff)) day.hidden++;
      }
      continue;
    }
    const runs = runsOf(seg, ws, isOff);
    const drawn = runs.reduce((sum, [, len]) => sum + len, 0);
    if (drawn < seg.span) {
      connectors.push({ item: seg.item, col: seg.col, span: seg.span, lane: seg.lane, flatLeft: seg.contL, flatRight: seg.contR });
    }
    runs.forEach(([col, len], i) => {
      pieces.push({
        item: seg.item,
        col,
        len,
        lane: seg.lane,
        lead: i === 0,
        startsHere: addDays(ws, col) === seg.item.start,
        endsHere: addDays(ws, col + len - 1) === seg.item.due,
        flatLeft: seg.contL && col === 0,
        flatRight: seg.contR && col + len === 7,
      });
    });
  }
  return { ws, days, pieces, connectors };
}

/** 주 한 줄의 높이에 막대를 몇 줄까지 그릴 수 있는지 */
export const lanesThatFit = (weekHeight: number): number =>
  Math.max(1, Math.floor((weekHeight - BAR.top - 4) / (BAR.height + BAR.gap)));
