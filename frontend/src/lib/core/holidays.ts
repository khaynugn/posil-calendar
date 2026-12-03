import { weekday, type ISODate } from "./dates";

/**
 * 공휴일 표: 날짜(YYYY-MM-DD) → 이름.
 * 표 자체는 Go 가 갖고 있고(internal/domain/holidays.go) 화면은 받아서 쓴다.
 * 매일 반복 업무가 쉬는 날을 건너뛰는 계산을 Go 가 하므로, 기준을 한 곳에 두려는 것이다.
 */
export type Holidays = Readonly<Record<ISODate, string>>;

/**
 * 쉬는 날인지 알려 주는 함수를 만든다. 쉬는 요일(0 일요일 ~ 6 토요일)이거나, holidaysOff 일 때 공휴일이면 쉬는 날이다.
 * 기본값은 설정의 기본값(토 · 일, 공휴일 쉼)과 같다. Go 의 Settings.IsOffDay 와 같은 기준이다.
 */
export const offDayChecker =
  (holidays: Holidays, offWeekdays: readonly number[] = [0, 6], holidaysOff = true) =>
  (d: ISODate): boolean =>
    offWeekdays.includes(weekday(d)) || (holidaysOff && holidays[d] !== undefined);
