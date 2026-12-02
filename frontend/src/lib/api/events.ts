import { Events } from "@wailsio/runtime";

// Go 쪽 internal/service/events.go, internal/shell/shell.go 와 같은 값이어야 한다.
export const EVENTS = {
  /** 업무 · 일정이 바뀜 */
  tasksChanged: "tasks:changed",
  /** 칩이 바뀜 */
  chipsChanged: "chips:changed",
  /** 설정이 바뀜 */
  settingsChanged: "settings:changed",
  /** 백업이 새로 생겼거나 백업 폴더가 바뀜 */
  backupChanged: "backup:changed",
  /** 본 창에게: 빠른 입력을 받아라 (달력 화면이면 위쪽 입력 칸, 아니면 빠른 입력 창) */
  quickFocus: "quick:focus",
  /** 빠른 입력 창에게: 방금 화면에 나타났다 */
  quickShown: "quick:shown",
  /** 빠른 입력 창에게: 이미 떠 있는데 또 불렸다 (단축키를 한 번 더 누름) */
  quickAgain: "quick:again",
  /** 본 창에게: 달력의 오늘을 보여라 (기한 알림을 눌렀을 때) */
  showToday: "show:today",
} as const;

export type AppEvent = (typeof EVENTS)[keyof typeof EVENTS];

/** 이벤트를 듣는다. 돌려주는 함수를 부르면 그만 듣는다. */
export const onEvent = (name: AppEvent, handler: () => void): (() => void) => Events.On(name, () => handler());
