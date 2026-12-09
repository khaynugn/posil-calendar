import type { Task } from "$lib/api";
import { addMonths, monthStart, type ISODate } from "$lib/core/dates";
import { clock } from "./clock.svelte";
import { data } from "./data.svelte";

/**
 * 달력 오른쪽 칸의 너비(px). 화면이 좁으면 달력 자리를 남기려고 이보다 좁게 그려질 수 있다 (MainWindow).
 * 최소 280 은 상세의 「12월 10일 (목) 20:00」(날짜 · 시각 단추 한 줄)이 줄바꿈되지 않는 너비(274)에 6px 여유를 둔 값이다.
 * 최대는 따로 막지 않고 달력 자리(CALENDAR_MIN_PX)만 남긴다. max 는 저장값이 잘못됐을 때의 한도다.
 * 최소보다 좁게 끌면 칸이 마우스를 따라 밀려 나가고(panelPeek), 놓을 때 collapseAt 보다 좁으면 접고 아니면 최소로 돌아온다.
 */
export const PANEL_WIDTH = { min: 280, max: 2000, initial: 300, step: 16, collapseAt: 140 } as const;

/**
 * 오른쪽 칸을 넓혀도 달력에 남기는 너비(px).
 * 가장 긴 공휴일 이름 "24 부처님오신날" 이 잘리지 않는 너비(768px)에 2px 여유를 둔 값이다
 * (WeekRow 의 칸 여백과 맞물린 값. 공휴일 표에 더 긴 이름이 생기면 다시 잰다). 창의 최소 너비(internal/shell 의 mainMinWidth)도 이 값으로 계산했다.
 */
export const CALENDAR_MIN_PX = 770;

// 오른쪽 칸의 너비 · 접힘은 업무 자료가 아니라 이 PC 의 화면 모양이라서 Go 의 설정이 아니라 브라우저 저장소에 둔다.
const PANEL_WIDTH_KEY = "panel.width";
const PANEL_CLOSED_KEY = "panel.closed";
const SIDE_COMPACT_KEY = "side.compact";
const clampPanelWidth = (width: number): number => Math.round(Math.min(PANEL_WIDTH.max, Math.max(PANEL_WIDTH.min, width)));

/** 업무를 오른쪽 단추로 눌러 띄운 메뉴: 어느 업무의 것이고 화면의 어디에 띄울지 */
export interface TaskMenuAt {
  taskId: number;
  x: number;
  y: number;
}

/**
 * 달력에게 보내는 이동 요청. month 는 그 달의 첫 주를 맨 위에 두고, reveal 은 그 날짜가 든 주가 보이게만 한다.
 * 달력(MonthGrid)이 받아 부드럽게 스크롤한 뒤 지운다.
 */
export interface CalendarJump {
  date: ISODate;
  mode: "month" | "reveal";
}

/** 본 창의 화면 (왼쪽 메뉴의 항목) */
export type Screen = "calendar" | "report" | "settings";

/**
 * 본 창에서 사용자가 지금 보고 있는 것: 어느 화면, 어느 달, 어느 날짜, 어느 업무, 어떤 걸러 보기.
 * 화면 조각끼리 직접 말하지 않고 이 상태를 읽고 바꾼다.
 */
class UiState {
  screen = $state<Screen>("calendar");
  /** 보고 있는 달 (그 달의 1일). 연속 달력에서는 화면 가운데에 있는 달이라 스크롤하면 바뀐다 (MonthGrid 가 고친다). */
  month = $state(monthStart(clock.today));
  /** 달력이 아직 처리하지 않은 이동 요청 */
  jump = $state<CalendarJump | null>(null);
  /** 고른 날짜. null 이면 오른쪽 칸에 날짜 미정 목록이 나온다. 처음에는 오늘을 골라 둔다. */
  day = $state<ISODate | null>(clock.today);
  /** 오른쪽 칸에 상세를 열어 둔 업무 번호 */
  taskId = $state<number | null>(null);
  /** 이 칩 가운데 하나라도 붙은 것만 보기. 비어 있으면 전부 */
  chipIds = $state<number[]>([]);
  /** 이 분류(업무 "task" · 일정 "event")만 보기. null 이면 전부 */
  kind = $state<string | null>(null);
  /** 달력에서 끝낸 업무 숨기기 */
  hideDone = $state(false);
  /** 방금 만든 업무라서, 상세가 열리면 제목을 바로 고칠 수 있게 커서를 둔다. */
  renaming = $state(false);
  /** 떠 있는 업무 메뉴. 없으면 null */
  menu = $state<TaskMenuAt | null>(null);
  /** 왼쪽 메뉴를 아이콘 줄로 좁혀 두었는지 */
  sideCompact = $state(localStorage.getItem(SIDE_COMPACT_KEY) === "1");
  /** 달력 오른쪽 칸을 펴 두었는지 */
  panelOpen = $state(localStorage.getItem(PANEL_CLOSED_KEY) !== "1");
  /** 끌어서 접은 칸을 다시 펼 때 쓸 너비. 끌어서 접을 때만 쓴다 */
  private reopenWidth = 0;
  /** 경계를 최소보다 좁게 끄는 동안 보이는 칸 자리(px). 끌고 있지 않으면 null */
  panelPeek = $state<number | null>(null);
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

  /** 달력 화면에서 그 날짜가 보이게 스크롤하고 그 날짜를 고른다. 빈 글자면 날짜 미정 목록을 보여 준다. */
  showDay(day: ISODate | "") {
    this.screen = "calendar";
    this.day = day || null;
    if (day) this.jump = { date: day, mode: "reveal" };
    this.taskId = null;
  }

  /** 오늘을 고르고 이번 달의 첫 주가 맨 위에 오게 한다. */
  goToday() {
    this.showDay(clock.today);
    this.showMonth(monthStart(clock.today));
  }

  /** 그 달의 첫 주가 맨 위에 오게 달력을 스크롤한다. 제목은 바로 그 달로 바뀐다. */
  showMonth(month: ISODate) {
    this.month = month;
    this.jump = { date: month, mode: "month" };
  }

  shiftMonth(months: number) {
    this.showMonth(addMonths(this.month, months));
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

  /** 업무 메뉴를 화면의 (x, y) 에 띄운다. 이미 떠 있던 메뉴는 닫힌다. */
  openMenu(taskId: number, x: number, y: number) {
    this.menu = { taskId, x, y };
  }

  closeMenu() {
    this.menu = null;
  }

  /** 왼쪽 메뉴를 아이콘 줄로 좁히거나 편다 (메뉴 머리 버튼 · Ctrl+B) */
  toggleSide() {
    this.sideCompact = !this.sideCompact;
    localStorage.setItem(SIDE_COMPACT_KEY, this.sideCompact ? "1" : "0");
  }

  /** 오른쪽 칸을 접거나 편다. 접으면 열어 둔 상세도 닫는다. */
  togglePanel() {
    this.panelOpen = !this.panelOpen;
    if (!this.panelOpen) this.taskId = null;
    localStorage.setItem(PANEL_CLOSED_KEY, this.panelOpen ? "0" : "1");
    if (this.panelOpen && this.reopenWidth) this.setPanelWidth(this.reopenWidth);
    this.reopenWidth = 0;
  }

  /**
   * 칸 경계를 끌어서 접는다. 다시 펴면 끌기 전 너비(width)로 열린다.
   * 지금 너비는 접히는 동안 그대로 두어야 칸이 넓어졌다가 접히는 일이 없으므로, 너비는 펼 때 바꾼다 (껐다 켜도 남게 저장은 지금).
   */
  collapsePanel(width: number) {
    this.togglePanel();
    this.reopenWidth = clampPanelWidth(width);
    localStorage.setItem(PANEL_WIDTH_KEY, String(this.reopenWidth));
  }

  /** 칸 너비를 바꾼다. 끄는 동안에는 save 를 끄고, 손을 뗄 때 savePanelWidth 로 한 번 저장한다 */
  setPanelWidth(width: number, save = true) {
    this.panelWidth = clampPanelWidth(width);
    if (save) this.savePanelWidth();
  }

  savePanelWidth() {
    localStorage.setItem(PANEL_WIDTH_KEY, String(this.panelWidth));
  }

  /** 칩 걸러 보기에 넣거나 뺀다. 여러 개를 고를 수 있다 */
  toggleChip(id: number) {
    this.chipIds = this.chipIds.includes(id) ? this.chipIds.filter((c) => c !== id) : [...this.chipIds, id];
  }

  toggleKind(kind: string) {
    this.kind = this.kind === kind ? null : kind;
  }
}

export const ui = new UiState();
