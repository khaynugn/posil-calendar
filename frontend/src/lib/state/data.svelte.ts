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
  /** 화면에 한 건씩 보이는 업무 · 일정 (반복 날짜의 예외 건 포함, 반복 원본 제외) */
  tasks = $state<Task[]>([]);
  /** 반복의 원본들. 달력 · 오른쪽 칸이 반복 날짜로 펼쳐 그린다 (repeat.ts expandSeries) */
  series = $state<Task[]>([]);
  chips = $state<Chip[]>([]);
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

  /** 창이 뜰 때 한 번 부른다. */
  async start() {
    onEvent(EVENTS.tasksChanged, () => this.reloadTasks());
    onEvent(EVENTS.chipsChanged, () => this.reloadChips());
    await Promise.all([this.reloadTasks(), this.reloadChips(), this.loadHolidays()]);
    this.ready = true;
  }

  // 변경 이벤트가 연달아 오면 읽기 요청도 연달아 나간다. 늦게 온 옛 응답이 새 목록을 덮지 않게 요청마다 번호를 매긴다.
  #taskRequest = 0;
  #chipRequest = 0;

  async reloadTasks() {
    const request = ++this.#taskRequest;
    try {
      const tasks = await api.tasks.list();
      if (request !== this.#taskRequest) return;
      this.tasks = tasks.filter((t) => !isSeries(t));
      this.series = tasks.filter(isSeries);
    } catch (e) {
      toast.error(e);
    }
  }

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
