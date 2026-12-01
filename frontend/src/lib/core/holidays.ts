import { isWeekend, type ISODate } from "./dates";

// 날짜가 해마다 같은 공휴일만 들어 있다.
// 설 · 추석 · 대체공휴일은 해마다 달라서 연도별 목록이 필요하다 (3단계에서 추가).
const FIXED_HOLIDAYS: Record<string, string> = {
  "01-01": "신정",
  "03-01": "삼일절",
  "05-05": "어린이날",
  "06-06": "현충일",
  "08-15": "광복절",
  "10-03": "개천절",
  "10-09": "한글날",
  "12-25": "성탄절",
};

/** 공휴일 이름. 공휴일이 아니면 빈 글자 */
export const holidayName = (d: ISODate): string => FIXED_HOLIDAYS[d.slice(5)] ?? "";

/** 쉬는 날(주말 · 공휴일)인지 */
export const isOffDay = (d: ISODate): boolean => isWeekend(d) || holidayName(d) !== "";
