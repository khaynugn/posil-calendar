import type { Task } from "$lib/api";
import { addMonths, monthStart, type ISODate } from "$lib/core/dates";
import { clock } from "./clock.svelte";
import { data } from "./data.svelte";

/** 본 창의 화면 (왼쪽 메뉴의 항목) */
export type Screen = "calendar" | "report" | "settings";

/**
 * 본 창에서 사용자가 지금 보고 있는 것: 어느 화면, 어느 달, 어느 날짜, 어느 업무, 어떤 걸러 보기.
 * 화면 조각끼리 직접 말하지 않고 이 상태를 읽고 바꾼다.
 */
class UiState {
  screen = $state<Screen>("calendar");
  /** 보고 있는 달 (그 달의 1일) */
  month = $state(monthStart(clock.today));
  /** 고른 날짜. null 이면 오른쪽 칸에 날짜 미정 목록이 나온다. 처음에는 오늘을 골라 둔다. */
  day = $state<ISODate | null>(clock.today);
  /** 오른쪽 칸에 상세를 열어 둔 업무 번호 */
  taskId = $state<number | null>(null);
  /** 이 칩이 붙은 것만 보기. null 이면 전부 */
  chipId = $state<number | null>(null);
  /** 달력에서 끝낸 업무 숨기기 */
  hideDone = $state(false);
  /** 방금 만든 업무라서, 상세가 열리면 제목을 바로 고칠 수 있게 커서를 둔다. */
  renaming = $state(false);

  /** 상세를 열어 둔 업무. 다른 창에서 지워졌으면 undefined 가 되어 상세가 저절로 닫힌다. */
  task = $derived<Task | undefined>(this.taskId === null ? undefined : data.tasks.find((t) => t.id === this.taskId));

  /** 날짜를 고른다. 이미 고른 날짜를 다시 누르면 선택이 풀린다. */
  toggleDay(day: ISODate) {
    this.day = this.day === day ? null : day;
    this.taskId = null;
  }

  clearDay() {
    this.day = null;
    this.taskId = null;
  }

  /** 달력 화면에서 그 날짜가 든 달로 옮겨 가 그 날짜를 고른다. 빈 글자면 날짜 미정 목록을 보여 준다. */
  showDay(day: ISODate | "") {
    this.screen = "calendar";
    this.day = day || null;
    if (day) this.month = monthStart(day);
    this.taskId = null;
  }

  goToday() {
    this.showDay(clock.today);
  }

  shiftMonth(months: number) {
    this.month = addMonths(this.month, months);
  }

  openTask(id: number, renaming = false) {
    this.taskId = id;
    this.renaming = renaming;
  }

  closeTask() {
    this.taskId = null;
  }

  /** 검색 결과처럼 화면 밖에 있을 수 있는 업무를 찾아가서 연다. */
  reveal(task: Task) {
    this.showDay(task.start);
    this.openTask(task.id);
  }

  toggleChip(id: number) {
    this.chipId = this.chipId === id ? null : id;
  }
}

export const ui = new UiState();
