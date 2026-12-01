import { today as todayOf } from "$lib/core/dates";

const CHECK_MS = 60_000;

/**
 * 오늘 날짜. 트레이에 며칠씩 떠 있는 프로그램이라 자정이 지나면 값이 바뀌어야 한다.
 * 화면 조각은 new Date() 를 직접 부르지 말고 clock.today 를 읽는다.
 */
class ClockState {
  today = $state(todayOf());

  constructor() {
    setInterval(() => {
      const now = todayOf();
      if (now !== this.today) this.today = now;
    }, CHECK_MS);
  }
}

export const clock = new ClockState();
