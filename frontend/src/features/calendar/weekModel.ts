// 달력 한 주를 그리기 위한 계산. 화면 조각(WeekRow · TaskBar)은 이 결과를 그리기만 한다.
import { addDays, monthStart, type ISODate } from "$lib/core/dates";
import { isActiveOn, layoutWeek, runsOf, type Span } from "$lib/core/layout";

/** 막대 치수(px). more 는 칸 맨 아래 "+N개" 줄의 높이다. CSS 에는 MonthGrid 가 변수로 넘겨준다. */
export const BAR = { top: 40, height: 26, gap: 3, more: 20 } as const;

/** 날짜 숫자 줄 아래에 막대가 n 줄 들어가는 주 한 줄의 높이 */
const heightFor = (lanes: number): number => BAR.top + 4 + lanes * (BAR.height + BAR.gap);

/**
 * 주 한 줄의 최소 높이(px): 막대 두 줄과 "+N개" 줄이 들어가는 높이. 창이 낮으면 주가 이보다 줄지 않고 달력 안에서 스크롤한다.
 * CSS 에는 MonthGrid 가 변수로 넘겨준다.
 */
export const MIN_WEEK_HEIGHT = heightFor(2) + BAR.more;

/** 연속 달력에서 한 화면에 들어오게 하는 주 수 */
export const WEEKS_IN_VIEW = 5;

/** 주 한 줄의 높이(px): 달력 높이에 5주가 들어가게 하되, 막대 두 줄이 들어가는 높이보다 낮아지지 않는다. */
export const weekHeightFor = (gridHeight: number): number => Math.max(MIN_WEEK_HEIGHT, Math.floor(gridHeight / WEEKS_IN_VIEW));

/** 그 주를 어느 달로 치는지: 주의 가운데 날(넷째 날)이 든 달. 달이 바뀌는 주는 날이 더 많은 쪽 달이 된다. */
export const monthOfWeek = (ws: ISODate): ISODate => monthStart(addDays(ws, 3));

/**
 * index 번째 주(높이 weekHeight)를 화면에 보이게 하려면 어디로 스크롤해야 하는지.
 * 이미 다 보이면 null, 위에 있으면 그 주가 맨 위에, 아래에 있으면 맨 아래에 오는 위치다.
 */
export function revealTop(index: number, weekHeight: number, scrollTop: number, viewHeight: number): number | null {
  const top = index * weekHeight;
  const bottom = top + weekHeight;
  if (top >= scrollTop && bottom <= scrollTop + viewHeight) return null;
  return top < scrollTop ? top : bottom - viewHeight;
}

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

/**
 * 주 한 줄에 막대를 몇 줄까지 그릴 수 있는지. weekHeight 는 달력 높이를 주 수로 나눈 값이다.
 * 주는 최소 높이 아래로 줄지 않으므로(그때는 스크롤), 나눈 값이 더 작아도 최소 높이만큼은 그린다.
 */
export const lanesThatFit = (weekHeight: number, withMore = false): number =>
  Math.floor((Math.max(weekHeight, MIN_WEEK_HEIGHT) - BAR.top - 4 - (withMore ? BAR.more : 0)) / (BAR.height + BAR.gap));

/**
 * 주 한 줄을 높이에 맞춰 그린다. 다 들어가면 칸 높이를 모두 막대에 쓰고,
 * 넘치는 날이 있으면 칸 맨 아래에 "+N개" 줄 자리를 비우고 다시 배정한다.
 */
export function fitWeek<T extends Span>(items: T[], ws: ISODate, weekHeight: number, isOff: (d: ISODate) => boolean): WeekModel<T> {
  const week = buildWeek(items, ws, lanesThatFit(weekHeight), isOff);
  return week.days.some((d) => d.hidden > 0) ? buildWeek(items, ws, lanesThatFit(weekHeight, true), isOff) : week;
}
