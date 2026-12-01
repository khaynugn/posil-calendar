import { isWeekend, type ISODate } from "./dates";

/**
 * 공휴일 표: 날짜(YYYY-MM-DD) → 이름.
 * 표 자체는 Go 가 갖고 있고(internal/domain/holidays.go) 화면은 받아서 쓴다.
 * 매일 반복 업무가 쉬는 날을 건너뛰는 계산을 Go 가 하므로, 기준을 한 곳에 두려는 것이다.
 */
export type Holidays = Readonly<Record<ISODate, string>>;

/** 쉬는 날(주말 · 공휴일)인지 알려 주는 함수를 만든다. */
export const offDayChecker =
  (holidays: Holidays) =>
  (d: ISODate): boolean =>
    isWeekend(d) || holidays[d] !== undefined;
