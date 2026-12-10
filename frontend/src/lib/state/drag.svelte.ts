import type { Task } from "$lib/api";
import type { DateRange } from "$lib/core/tasks";

/** 달력에 놓은 뒤 「이동 · 복사」 고르기를 기다리는 업무. x · y 는 놓은 마우스 자리 (DropMenu 가 그 자리에 뜬다) */
export type Dropped = { task: Task; range: DateRange; x: number; y: number };

/**
 * 끌어서 옮기기 · 기간 조절이 진행 중인 동안의 상태.
 * 달력(막대, 날짜 칸)과 오른쪽 칸(목록, 날짜 미정 놓는 자리)이 함께 본다.
 */
class DragState {
  /** 옮기는 중인 업무. grab 은 잡은 칸이 시작일에서 며칠째인지(0부터)다. */
  moving = $state<{ task: Task; grab: number } | null>(null);
  /** 지금 놓으면 들어갈 기간. 달력이 이 날짜들을 칠해 보여 준다. */
  target = $state<DateRange | null>(null);
  /** 「날짜 미정」 놓는 자리 위에 있는지 */
  overInbox = $state(false);
  /** 막대 끝을 끌어 기간을 조절하는 중인 업무와, 지금까지 끈 기간 */
  resizing = $state<({ id: number; edge: "start" | "due" } & DateRange) | null>(null);
  /** 달력에 놓고 이동 · 복사를 고르는 중인 것 */
  dropped = $state<Dropped | null>(null);

  /** 달력이 칠해 보여 줄 기간: 끄는 중이면 지금 놓을 자리, 놓고 고르는 중이면 놓은 자리 */
  get preview(): DateRange | null {
    return this.target ?? this.dropped?.range ?? null;
  }

  startMove(task: Task, grab: number) {
    this.moving = { task, grab };
  }

  /** 끌고 지나가는 자리를 알린다. 놓을 수 없는 곳이면 둘 다 비운다. */
  hover(target: DateRange | null, overInbox = false) {
    // dragover 는 같은 자리에서도 계속 오므로, 바뀌었을 때만 고친다 (새 값을 넣으면 칠한 칸이 모두 다시 계산된다)
    if (target?.start !== this.target?.start || target?.due !== this.target?.due) this.target = target;
    this.overInbox = overInbox;
  }

  /**
   * 옮기기를 끝낸다. 놓은 뒤 원래 막대가 화면에서 사라지면 dragend 가 오지 않으므로,
   * dragend 와 drop 양쪽에서 부른다.
   */
  endMove() {
    this.moving = null;
    this.hover(null);
  }
}

export const drag = new DragState();
