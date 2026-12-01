// 사용자가 데이터를 바꾸는 동작 모음. 화면 조각은 api 를 직접 부르지 않고 여기를 거친다.
// 실패하면 알림을 띄우고 false(또는 undefined)를 돌려주므로, 화면 조각은 try/catch 를 쓰지 않는다.
// 저장이 끝나면 Go 가 변경 이벤트를 보내고 목록은 그때 다시 읽힌다 (data.svelte.ts).
import { api, Kind, Priority, Status, type Chip, type Task, type TaskPatch } from "$lib/api";
import type { ISODate } from "$lib/core/dates";
import { nextChipHue } from "$lib/core/palette";
import type { DateRange } from "$lib/core/tasks";
import { data } from "./data.svelte";
import { toast } from "./toast.svelte";
import { ui } from "./ui.svelte";

/** 날짜 칸을 두 번 눌러 만든 업무의 임시 제목. 상세가 열리면 바로 고쳐 쓴다. */
const NEW_TITLE = "새 업무";

// 상태 동그라미를 누를 때마다 넘어가는 순서. 멈춤은 상세에서만 고르고, 누르면 다시 진행중이 된다.
const NEXT_STATUS: Partial<Record<Status, Status>> = {
  [Status.StatusTodo]: Status.StatusDoing,
  [Status.StatusDoing]: Status.StatusDone,
  [Status.StatusDone]: Status.StatusTodo,
  [Status.StatusHold]: Status.StatusDoing,
};

export interface NewTask {
  kind: Kind;
  title: string;
  start: ISODate | "";
  due: ISODate | "";
  priority: Priority;
  /** 붙일 칩 이름. 없는 칩은 새로 만든다 */
  chipNames: string[];
}

const ok = (work: Promise<unknown>): Promise<boolean> =>
  work.then(
    () => true,
    (e) => {
      toast.error(e);
      return false;
    },
  );

/** 이름으로 칩을 찾고, 없는 것은 만든다. 한 번에 여러 개를 만들 때 색이 겹치지 않게 순서대로 고른다. */
async function chipIdsFor(names: string[]): Promise<number[]> {
  const ids: number[] = [];
  let created = 0;
  for (const name of names) {
    const chip = data.findChip(name) ?? (await api.chips.ensure(name, nextChipHue(data.chips.length + created++)));
    if (!ids.includes(chip.id)) ids.push(chip.id);
  }
  return ids;
}

export const actions = {
  /** 업무 · 일정을 추가한다. 실패하면 undefined */
  async add(input: NewTask): Promise<Task | undefined> {
    try {
      const { chipNames, ...fields } = input;
      return await api.tasks.create({ ...fields, time: "", chipIds: await chipIdsFor(chipNames) });
    } catch (e) {
      toast.error(e);
      return undefined;
    }
  },

  /** 그 날짜(빈 글자면 날짜 미정)에 새 업무를 만들고 상세를 연다. */
  async createAt(day: ISODate | "") {
    const task = await actions.add({ kind: Kind.KindTask, title: NEW_TITLE, start: day, due: day, priority: Priority.PriorityNormal, chipNames: [] });
    if (!task) return;
    // 상세는 목록에 그 업무가 있어야 열리므로, 변경 이벤트를 기다리지 않고 바로 다시 읽는다.
    await data.reloadTasks();
    ui.showDay(day);
    ui.openTask(task.id, true);
  },

  update: (id: number, patch: TaskPatch) => ok(api.tasks.update(id, patch)),

  /** 기간을 바꾼다. 둘 다 빈 글자면 날짜 미정으로 보낸다. */
  setRange: (id: number, range: DateRange) => actions.update(id, { start: range.start, due: range.due }),

  cycleStatus: (task: Task) => actions.update(task.id, { status: NEXT_STATUS[task.status] ?? Status.StatusTodo }),

  async remove(task: Task) {
    if (!(await ok(api.tasks.delete(task.id)))) return;
    if (ui.taskId === task.id) ui.closeTask();
    toast.show("삭제했습니다");
  },

  addCheck: (taskId: number, text: string) => ok(api.tasks.addCheck(taskId, text)),
  setCheckDone: (checkId: number, done: boolean) => ok(api.tasks.setCheckDone(checkId, done)),
  removeCheck: (checkId: number) => ok(api.tasks.deleteCheck(checkId)),
  addLog: (taskId: number, text: string) => ok(api.tasks.addLog(taskId, text)),
  removeLog: (logId: number) => ok(api.tasks.deleteLog(logId)),

  /** 업무에 칩을 붙이거나 뗀다. */
  toggleChip: (task: Task, chipId: number) =>
    actions.update(task.id, {
      chipIds: task.chipIds.includes(chipId) ? task.chipIds.filter((id) => id !== chipId) : [...task.chipIds, chipId],
    }),

  /** 이름으로 칩을 붙인다. 없는 칩이면 만들어서 붙인다. */
  async attachChip(task: Task, name: string): Promise<boolean> {
    try {
      const [chipId] = await chipIdsFor([name]);
      if (chipId !== undefined && !task.chipIds.includes(chipId)) await api.tasks.update(task.id, { chipIds: [...task.chipIds, chipId] });
      return true;
    } catch (e) {
      toast.error(e);
      return false;
    }
  },

  /** 색을 골라 칩을 만든다. 같은 이름이 있으면 만들지 않고 알려 준다. */
  async createChip(name: string, hue: number): Promise<boolean> {
    if (data.findChip(name)) {
      toast.show("이미 있는 칩입니다", true);
      return false;
    }
    return ok(api.chips.ensure(name, hue));
  },

  async removeChip(chip: Chip) {
    if (!(await ok(api.chips.delete(chip.id)))) return;
    if (ui.chipId === chip.id) ui.chipId = null;
    toast.show(`「${chip.name}」 칩을 지웠습니다`);
  },
};
