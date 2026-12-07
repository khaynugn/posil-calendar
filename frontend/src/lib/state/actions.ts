// 사용자가 데이터를 바꾸는 동작 모음. 화면 조각은 api 를 직접 부르지 않고 여기를 거친다.
// 실패하면 알림을 띄우고 false(또는 undefined)를 돌려주므로, 화면 조각은 try/catch 를 쓰지 않는다.
// 저장이 끝나면 Go 가 변경 이벤트를 보내고 목록은 그때 다시 읽힌다 (data.svelte.ts).
import { api, Kind, Priority, Status, type Chip, type ExportFormat, type Task, type TaskPatch } from "$lib/api";
import { mdw, type ISODate } from "$lib/core/dates";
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

/** 상태 목록에서 고르는 값: 업무의 상태 넷 또는 일정 */
export type StatusChoice = Status | "event";

export interface NewTask {
  /** 주지 않으면 업무 */
  kind?: Kind;
  title: string;
  start: ISODate | "";
  due: ISODate | "";
  /** 시작 시각 "HH:MM". 없으면 빈 글자 */
  time: string;
  /** 종료(마감) 시각 "HH:MM". 하루짜리면 그날 끝나는 시각, 기간이면 마감일의 시각. 없으면 빈 글자 */
  dueTime: string;
  priority: Priority;
}

const ok = (work: Promise<unknown>): Promise<boolean> =>
  work.then(
    () => true,
    (e) => {
      toast.error(e);
      return false;
    },
  );

/** 일이 끝나면 message 가 돌려준 글을 알림으로 띄운다 (글이 없으면 띄우지 않는다). 실패하면 오류를 알린다. */
async function told<T>(work: Promise<T>, message: (result: T) => string | false): Promise<void> {
  try {
    const text = message(await work);
    if (text) toast.show(text);
  } catch (e) {
    toast.error(e);
  }
}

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
  /** 업무를 추가한다. 실패하면 undefined */
  async add(input: NewTask): Promise<Task | undefined> {
    try {
      return await api.tasks.create({ kind: Kind.KindTask, ...input, chipIds: [] });
    } catch (e) {
      toast.error(e);
      return undefined;
    }
  },

  /** 그 날짜(빈 글자면 날짜 미정)에 새 업무를 만들고 상세를 연다. */
  async createAt(day: ISODate | "") {
    const task = await actions.add({ title: NEW_TITLE, start: day, due: day, time: "", dueTime: "", priority: Priority.PriorityNormal });
    if (!task) return;
    // 상세는 목록에 그 업무가 있어야 열리므로, 변경 이벤트를 기다리지 않고 바로 다시 읽는다.
    await data.reloadTasks();
    ui.showDay(day);
    ui.openTask(task.id, true);
  },

  /** 업무의 일부를 고친다. 반복 업무를 끝내서 다음 건이 생겼으면 언제 것인지 알려 준다. */
  async update(id: number, patch: TaskPatch): Promise<boolean> {
    try {
      const nextStart = await api.tasks.update(id, patch);
      if (nextStart) toast.show(`다음 건을 ${mdw(nextStart)}에 만들었습니다`);
      return true;
    } catch (e) {
      toast.error(e);
      return false;
    }
  },

  /** 기간을 바꾼다. 둘 다 빈 글자면 날짜 미정으로 보낸다. */
  setRange: (id: number, range: DateRange) => actions.update(id, { start: range.start, due: range.due }),

  /** 상태 목록에서 고른 값을 저장한다. 일정을 고르면 일정이 되고, 일정에서 상태를 고르면 그 상태의 업무로 돌아간다. */
  pickStatus(task: Task, choice: StatusChoice) {
    const event = task.kind === Kind.KindEvent;
    if (choice === "event") return event ? Promise.resolve(true) : actions.update(task.id, { kind: Kind.KindEvent });
    if (event) return actions.update(task.id, { kind: Kind.KindTask, status: choice });
    return choice === task.status ? Promise.resolve(true) : actions.update(task.id, { status: choice });
  },

  cycleStatus: (task: Task) => actions.update(task.id, { status: NEXT_STATUS[task.status] ?? Status.StatusTodo }),

  /** 사본을 만들고 그 상세를 연다 (제목 · 날짜를 바로 고칠 수 있게). */
  async duplicate(task: Task) {
    try {
      const copy = await api.tasks.duplicate(task.id);
      // 상세는 목록에 그 업무가 있어야 열리므로, 변경 이벤트를 기다리지 않고 바로 다시 읽는다.
      await data.reloadTasks();
      ui.openTask(copy.id);
      toast.show("복제했습니다");
    } catch (e) {
      toast.error(e);
    }
  },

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

  setChipHue: (chip: Chip, hue: number) => (chip.hue === hue ? Promise.resolve(true) : ok(api.chips.setHue(chip.id, hue))),

  async removeChip(chip: Chip) {
    if (!(await ok(api.chips.delete(chip.id)))) return;
    if (ui.chipId === chip.id) ui.chipId = null;
    toast.show(`「${chip.name}」 칩을 지웠습니다`);
  },

  /* 백업 · 내보내기. 사용자가 대화상자에서 취소한 것은 실패가 아니므로 아무 알림도 띄우지 않는다. */

  async backupNow() {
    await told(api.backup.now(), (name) => `${name} 로 저장했습니다`);
  },
  openBackupFolder: () => ok(api.backup.openFolder()),
  async chooseBackupFolder() {
    await told(api.backup.chooseFolder(), (done) => done && "백업 폴더를 바꿨습니다");
  },
  async restore() {
    await told(api.backup.restore(), (done) => {
      if (!done) return false;
      // 복원한 데이터에는 걸러 보던 칩이나 열어 둔 업무가 없을 수 있다. 그대로 두면 달력이 비어 보인다.
      ui.chipId = null;
      ui.closeTask();
      return "백업의 내용으로 바꿨습니다";
    });
  },
  async exportTasks(format: ExportFormat) {
    await told(api.export.tasks(format), (done) => done && "내보냈습니다");
  },
  async saveText(name: string, text: string) {
    await told(api.export.text(name, text), (done) => done && "저장했습니다");
  },
  async copyText(text: string) {
    await told(api.clipboard.setText(text), () => "복사했습니다");
  },
};
