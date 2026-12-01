import { Events } from "@wailsio/runtime";

// Go 쪽 internal/service/events.go, internal/shell/shell.go 와 같은 값이어야 한다.
export const EVENTS = {
  /** 업무 · 일정이 바뀜 */
  tasksChanged: "tasks:changed",
  /** 칩이 바뀜 */
  chipsChanged: "chips:changed",
  /** 본 창에게: 위쪽 입력 칸에 커서를 둬라 */
  quickFocus: "quick:focus",
  /** 빠른 입력 창에게: 방금 화면에 나타났다 */
  quickShown: "quick:shown",
} as const;

export type AppEvent = (typeof EVENTS)[keyof typeof EVENTS];

/** 이벤트를 듣는다. 돌려주는 함수를 부르면 그만 듣는다. */
export const onEvent = (name: AppEvent, handler: () => void): (() => void) => Events.On(name, () => handler());
