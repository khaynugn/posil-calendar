import { api, type Chip, type Task } from "$lib/api";
import { EVENTS, onEvent } from "$lib/api/events";
import { chipKey } from "$lib/core/chips";
import { toDate, type ISODate } from "$lib/core/dates";
import { offDayChecker, type Holidays } from "$lib/core/holidays";
import { isSeries } from "$lib/core/repeat";
import { clock } from "./clock.svelte";
import { prefs } from "./prefs.svelte";
import { toast } from "./toast.svelte";

// 공휴일을 받아 둘 범위(올해 기준). 달력을 이 범위 밖으로 넘기면 공휴일 표시가 없다.
const HOLIDAY_YEARS_BACK = 5;
const HOLIDAY_YEARS_AHEAD = 10;

/**
 * 업무 · 칩 목록과 공휴일 표. 기준은 항상 Go(DB)다.
 * 어느 창에서 바꾸든 Go 가 변경 이벤트를 모든 창에 보내고, 각 창은 그때 목록을 다시 읽는다.
 */
class DataState {
  // 목록은 늘 통째로 바꾸고 안을 고치지 않는다. 그래서 깊이 추적하지 않는 raw 로 둔다 (깊은 $state 면 목록을 훑는 계산이 4배쯤 느려진다).
  // 안의 값을 직접 고쳐도 화면이 바뀌지 않으니, 바꿀 때는 새 배열을 넣는다.
  /** 화면에 한 건씩 보이는 업무 · 일정 (반복 날짜의 예외 건 포함, 반복 원본 제외) */
  tasks = $state.raw<Task[]>([]);
  /** 반복의 원본들. 달력 · 오른쪽 칸이 반복 날짜로 펼쳐 그린다 (repeat.ts expandSeries) */
  series = $state.raw<Task[]>([]);
  chips = $state.raw<Chip[]>([]);
  holidays = $state<Holidays>({});
  ready = $state(false);

  chipById = $derived(new Map(this.chips.map((c) => [c.id, c])));
  /** 쉬는 날(설정의 쉬는 요일, 공휴일에 쉼)인지 */
  isOffDay = $derived(offDayChecker(this.holidays, prefs.settings.offWeekdays ?? [], prefs.settings.holidaysOff));

  /** 업무의 대표 색(첫 칩의 색상 각도). 칩이 없으면 undefined */
  hueOf(task: Task): number | undefined {
    const first = task.chipIds[0];
    return first === undefined ? undefined : this.chipById.get(first)?.hue;
  }

  /** 이름으로 칩을 찾는다 (띄어쓰기 · 대소문자 무시). */
  findChip(name: string): Chip | undefined {
    const key = chipKey(name);
    return this.chips.find((c) => chipKey(c.name) === key);
  }

  /** 공휴일 이름. 공휴일이 아니면 빈 글자 */
  holidayName(date: ISODate): string {
    return this.holidays[date] ?? "";
  }

  /** 본 창이 뜰 때 한 번 부른다. */
  async start() {
    onEvent(EVENTS.tasksChanged, () => this.reloadTasks());
    await Promise.all([this.reloadTasks(), this.startChips()]);
    this.ready = true;
  }

  /** 빠른 입력 창이 뜰 때 한 번 부른다. 업무 목록은 쓰지 않으므로 칩과 공휴일만 읽는다. */
  async startChips() {
    onEvent(EVENTS.chipsChanged, () => this.reloadChips());
    await Promise.all([this.reloadChips(), this.loadHolidays()]);
  }

  // 업무 목록 읽기는 한 번에 하나만 보낸다. 읽는 중에 또 부르면 끝난 뒤 한 번 더 읽고, 그동안 부른 쪽은 모두 그 마지막 읽기를 기다린다.
  #loading: Promise<void> | null = null;
  #again = false;

  /** 업무 목록을 다시 읽는다. 돌려준 약속은 부른 뒤에 시작한 읽기가 목록에 들어가면 풀린다. */
  reloadTasks(): Promise<void> {
    if (this.#loading) {
      this.#again = true;
      return this.#loading;
    }
    this.#loading = this.#loadTasks().finally(() => (this.#loading = null));
    return this.#loading;
  }

  async #loadTasks() {
    do {
      this.#again = false;
      try {
        const tasks = await api.tasks.list();
        if (this.#again) continue; // 읽는 동안 또 바뀌었다. 곧 다시 읽으니 옛 목록은 넣지 않는다
        this.tasks = tasks.filter((t) => !isSeries(t));
        this.series = tasks.filter(isSeries);
        this.#settleWaiters();
      } catch (e) {
        toast.error(e);
        // 읽는 동안 다시 읽어 달라는 요청이 왔으면 그 변경을 놓치지 않게 한 번 더 읽는다
        if (!this.#again) return;
      }
    } while (this.#again);
  }

  // 목록에 어떤 결과가 들어오기를 기다리는 쪽들 (whenListed)
  #waiters: { ready: (tasks: Task[]) => boolean; resolve: () => void }[] = [];

  #settleWaiters() {
    this.#waiters = this.#waiters.filter((w) => {
      if (!w.ready(this.tasks)) return true;
      w.resolve();
      return false;
    });
  }

  /**
   * 목록이 ready 를 만족할 때 풀린다 (이미 만족하면 바로).
   * 바꾸기가 성공한 뒤에 부른다: Go 가 저장한 뒤 변경 알림을 보내고 이 창이 그때 목록을 다시 읽으므로, 직접 또 읽지 않고 결과가 들어오기를 기다린다.
   * 알림 순서와 상관없이 내 결과가 든 목록을 기다리므로, 다른 창의 변경 알림이 먼저 와도 일찍 풀리지 않는다.
   */
  whenListed(ready: (tasks: Task[]) => boolean): Promise<void> {
    if (ready(this.tasks)) return Promise.resolve();
    return new Promise((resolve) => this.#waiters.push({ ready, resolve }));
  }

  #chipRequest = 0;

  async reloadChips() {
    const request = ++this.#chipRequest;
    try {
      const chips = await api.chips.list();
      if (request === this.#chipRequest) this.chips = chips;
    } catch (e) {
      toast.error(e);
    }
  }

  async loadHolidays() {
    const year = toDate(clock.today).getFullYear();
    try {
      this.holidays = await api.calendar.holidays(year - HOLIDAY_YEARS_BACK, year + HOLIDAY_YEARS_AHEAD);
    } catch (e) {
      toast.error(e);
    }
  }
}

export const data = new DataState();
