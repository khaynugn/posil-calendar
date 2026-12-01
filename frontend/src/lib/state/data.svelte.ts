import { api, type Chip, type Task } from "$lib/api";
import { EVENTS, onEvent } from "$lib/api/events";
import { chipKey } from "$lib/core/chips";
import { toast } from "./toast.svelte";

/**
 * 업무 · 칩 목록. 기준은 항상 DB 다.
 * 어느 창에서 바꾸든 Go 가 변경 이벤트를 모든 창에 보내고, 각 창은 그때 목록을 다시 읽는다.
 */
class DataState {
  tasks = $state<Task[]>([]);
  chips = $state<Chip[]>([]);
  ready = $state(false);

  chipById = $derived(new Map(this.chips.map((c) => [c.id, c])));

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

  /** 창이 뜰 때 한 번 부른다. */
  async start() {
    onEvent(EVENTS.tasksChanged, () => this.reloadTasks());
    onEvent(EVENTS.chipsChanged, () => this.reloadChips());
    await Promise.all([this.reloadTasks(), this.reloadChips()]);
    this.ready = true;
  }

  async reloadTasks() {
    try {
      this.tasks = await api.tasks.list();
    } catch (e) {
      toast.error(e);
    }
  }

  async reloadChips() {
    try {
      this.chips = await api.chips.list();
    } catch (e) {
      toast.error(e);
    }
  }
}

export const data = new DataState();
