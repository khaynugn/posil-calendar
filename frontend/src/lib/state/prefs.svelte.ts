import type { WeekFirst } from "$lib/core/dates";

/**
 * 사용자 설정. 지금은 기본값만 있고, 설정 화면과 저장은 3단계에서 붙인다.
 * 화면 조각은 값을 직접 적지 말고 여기서 읽는다.
 */
class PrefsState {
  /** 주 시작 요일: 0 = 일요일 */
  weekFirst = $state<WeekFirst>(0);
  /** 막대에서 주말 · 공휴일을 비울지 */
  skipOffDays = $state(true);
}

export const prefs = new PrefsState();
