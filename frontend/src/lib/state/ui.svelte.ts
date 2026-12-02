import type { Task } from "$lib/api";
import { addMonths, monthStart, type ISODate } from "$lib/core/dates";
import { clock } from "./clock.svelte";
import { data } from "./data.svelte";

/** 달력 오른쪽 칸의 너비(px). 화면이 좁으면 달력 자리를 남기려고 이보다 좁게 그려질 수 있다 (MainWindow). */
export const PANEL_WIDTH = { min: 272, max: 640, initial: 348, step: 16 } as const;

// 오른쪽 칸의 너비 · 접힘은 업무 자료가 아니라 이 PC 의 화면 모양이라서 Go 의 설정이 아니라 브라우저 저장소에 둔다.
const PANEL_WIDTH_KEY = "panel.width";
const PANEL_CLOSED_KEY = "panel.closed";
const clampPanelWidth = (width: number): number => Math.round(Math.min(PANEL_WIDTH.max, Math.max(PANEL_WIDTH.min, width)));

/** 업무를 오른쪽 단추로 눌러 띄운 메뉴: 어느 업무의 것이고 화면의 어디에 띄울지 */
export interface TaskMenuAt {
  taskId: number;
  x: number;
  y: number;
}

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
  /** 떠 있는 업무 메뉴. 없으면 null */
  menu = $state<TaskMenuAt | null>(null);
  /** 달력 오른쪽 칸을 펴 두었는지 */
  panelOpen = $state(localStorage.getItem(PANEL_CLOSED_KEY) !== "1");
  /** 달력 오른쪽 칸의 너비(px) */
  panelWidth = $state(clampPanelWidth(Number(localStorage.getItem(PANEL_WIDTH_KEY)) || PANEL_WIDTH.initial));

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

  /** 상세는 오른쪽 칸에 뜨므로, 접어 두었으면 편다. */
  openTask(id: number, renaming = false) {
    this.taskId = id;
    this.renaming = renaming;
    if (!this.panelOpen) this.togglePanel();
  }

  closeTask() {
    this.taskId = null;
  }

  /** 검색 결과처럼 화면 밖에 있을 수 있는 업무를 찾아가서 연다. */
  reveal(task: Task) {
    this.showDay(task.start);
    this.openTask(task.id);
  }

  /** 업무 메뉴를 화면의 (x, y) 에 띄운다. 이미 떠 있던 메뉴는 닫힌다. */
  openMenu(taskId: number, x: number, y: number) {
    this.menu = { taskId, x, y };
  }

  closeMenu() {
    this.menu = null;
  }

  /** 오른쪽 칸을 접거나 편다. 접으면 열어 둔 상세도 닫는다. */
  togglePanel() {
    this.panelOpen = !this.panelOpen;
    if (!this.panelOpen) this.taskId = null;
    localStorage.setItem(PANEL_CLOSED_KEY, this.panelOpen ? "0" : "1");
  }

  setPanelWidth(width: number) {
    this.panelWidth = clampPanelWidth(width);
    localStorage.setItem(PANEL_WIDTH_KEY, String(this.panelWidth));
  }

  toggleChip(id: number) {
    this.chipId = this.chipId === id ? null : id;
  }
}

export const ui = new UiState();
