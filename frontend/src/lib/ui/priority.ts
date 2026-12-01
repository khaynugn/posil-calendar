import { Priority } from "$lib/api";

/** 우선순위를 화면에 보여 주는 이름과 색. 색은 높음 빨강, 보통 노랑, 낮음 파랑이다. */
export interface PriorityOption {
  value: Priority;
  label: string;
  /** 칩 색상 각도. 보통은 노란 칩이라 없다 */
  hue?: number;
}

export const PRIORITY_OPTIONS: readonly PriorityOption[] = [
  { value: Priority.PriorityHigh, label: "높음", hue: 22 },
  { value: Priority.PriorityNormal, label: "보통" },
  { value: Priority.PriorityLow, label: "낮음", hue: 230 },
];

export const priorityOption = (value: Priority): PriorityOption =>
  PRIORITY_OPTIONS.find((o) => o.value === value) ?? PRIORITY_OPTIONS[1]!;
