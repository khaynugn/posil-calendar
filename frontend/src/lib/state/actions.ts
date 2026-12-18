// 사용자가 데이터를 바꾸는 동작 모음. 화면 조각은 api 를 직접 부르지 않고 여기를 거친다.
// 실패하면 알림을 띄우고 false(또는 undefined)를 돌려주므로, 화면 조각은 try/catch 를 쓰지 않는다.
// 저장이 끝나면 Go 가 변경 이벤트를 보내고 목록은 그때 다시 읽힌다 (data.svelte.ts).
import { api, Kind, Status, type Chip, type DeleteScope, type ExportFormat, type Task, type TaskPatch } from "$lib/api";
import type { ISODate } from "$lib/core/dates";
import { nextChipHue } from "$lib/core/palette";
import { isPlanned } from "$lib/core/repeat";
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
  /** 주지 않으면 업무 */
  kind?: Kind;
  title: string;
  start: ISODate | "";
  due: ISODate | "";
  /** 시작 시각 "HH:MM". 없으면 빈 글자 */
  time: string;
  /** 종료(마감) 시각 "HH:MM". 하루짜리면 그날 끝나는 시각, 기간이면 마감일의 시각. 없으면 빈 글자 */
  dueTime: string;
  /** 중요 표시. 빼면 일반 */
  important?: boolean;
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

/**
 * 업무마다 칩 바꾸기를 누른 순서대로 하나씩 저장한다. 다음 것은 앞의 저장이 목록에 다시 읽힌 뒤의 칩에서 계산한다.
 * 칩은 목록 전체(chipIds)로 저장하므로, 그러지 않으면 칩 두 개를 연달아 눌렀을 때 뒤 요청이 앞 결과를 모른 채 덮어써 앞 칩이 사라진다.
 */
const chipEdits = new Map<number, Promise<boolean>>();

function editChips(task: Task, change: (chipIds: number[]) => Promise<number[]> | number[]): Promise<boolean> {
  const save = async () => {
    const before = data.tasks.find((t) => t.id === task.id)?.chipIds ?? task.chipIds;
    const after = await change(before);
    if (after.length === before.length && after.every((id) => before.includes(id))) return;
    await api.tasks.update(task.id, { chipIds: after });
    await data.reloadTasks();
  };
  const done = ok((chipEdits.get(task.id) ?? Promise.resolve(true)).then(save));
  chipEdits.set(task.id, done);
  done.then(() => chipEdits.get(task.id) === done && chipEdits.delete(task.id));
  return done;
}

/** 목록에 그 번호의 업무가 있는지 (data.whenListed 로 기다릴 때) */
const has = (id: number) => (tasks: Task[]) => tasks.some((t) => t.id === id);

export const actions = {
  /** 업무를 추가한다. 실패하면 undefined */
  async add(input: NewTask): Promise<Task | undefined> {
    try {
      return await api.tasks.create({ kind: Kind.KindTask, important: false, ...input, chipIds: [] });
    } catch (e) {
      toast.error(e);
      return undefined;
    }
  },

  /** 그 날짜(빈 글자면 날짜 미정)에 새 업무를 만들고 상세를 연다. */
  async createAt(day: ISODate | "") {
    const task = await actions.add({ title: NEW_TITLE, start: day, due: day, time: "", dueTime: "" });
    if (!task) return;
    await data.whenListed(has(task.id)); // 상세는 목록에 그 업무가 있어야 열린다
    ui.showDay(day);
    ui.openTask(task.id, true);
  },

  /**
   * 업무의 일부를 고친다. 반복 날짜의 예외 건이면 Go 가 값에 따라 반복 전체 또는 그 날에만 적용한다
   * (제목 · 분류 · 중요 · 칩 · 시각 · 반복 주기는 전체, 날짜 · 상태 · 멈춘 사유는 그 날).
   */
  update: (id: number, patch: TaskPatch) => ok(api.tasks.update(id, patch)),

  /** 기간을 바꾼다. 둘 다 빈 글자면 날짜 미정으로 보낸다. */
  setRange: (id: number, range: DateRange) => actions.update(id, { start: range.start, due: range.due }),

  /**
   * 화면의 건을 실제 업무로 돌려준다. 반복 날짜(planned)면 그 날짜의 예외 건을 만들어(이미 있으면 그것을) 돌려준다.
   * 반복 날짜를 열거나 고치는 동작은 모두 이것을 먼저 거친다. 실패하면 undefined
   */
  async realize(task: Task): Promise<Task | undefined> {
    if (!isPlanned(task)) return task;
    try {
      const real = await api.tasks.occurrence(task.id, task.seriesDate);
      await data.whenListed(has(real.id)); // 상세 · 메뉴는 목록에 그 업무가 있어야 열린다
      return real;
    } catch (e) {
      toast.error(e);
      return undefined;
    }
  },

  /**
   * 알림을 눌렀을 때: 그 업무를 달력에서 보여 주고 상세를 연다. 반복 원본이면 date 의 반복 날짜를 예외 건으로 바꿔서 연다.
   * 그 사이 지워졌으면 그 날짜만 보여 준다.
   */
  async reveal(id: number, date: ISODate) {
    let task = data.tasks.find((t) => t.id === id);
    if (!task && data.series.some((s) => s.id === id)) {
      try {
        task = await api.tasks.occurrence(id, date);
        await data.whenListed(has(task.id));
      } catch (e) {
        toast.error(e);
      }
    }
    ui.showDay(task?.start || date);
    if (task) ui.openTask(task.id);
  },

  /** 상세를 연다 (반복 날짜면 예외 건으로 바꿔서) */
  async open(task: Task) {
    const real = await actions.realize(task);
    if (real) ui.openTask(real.id);
  },

  /** 업무 메뉴를 화면의 (x, y) 에 띄운다 (반복 날짜면 예외 건으로 바꿔서) */
  async openMenu(task: Task, x: number, y: number) {
    const real = await actions.realize(task);
    if (real) ui.openMenu(real.id, x, y);
  },

  /** 끌어 놓은 기간으로 옮긴다 (반복 날짜면 그 날만 옮긴다) */
  async moveTo(task: Task, range: DateRange) {
    if (range.start === task.start && range.due === task.due) return;
    const real = await actions.realize(task);
    if (real) await actions.setRange(real.id, range);
  },

  /**
   * 끌어 놓은 기간에 사본을 만든다. 반복 날짜는 예외 건으로 바꾸지 않는다:
   * 그 id 가 반복 원본이라 원본에서 그날 모양의 평범한 업무를 만들고, 반복은 그대로 둔다.
   */
  copyTo: (task: Task, range: DateRange) => ok(api.tasks.duplicateTo(task.id, range.start, range.due)),

  /** 분류(업무 · 일정)를 바꾼다. 일정이 되면 상태가 대기로 돌아간다 (Go 의 Task.Apply). */
  setKind: (task: Task, kind: Kind) => (kind === task.kind ? Promise.resolve(true) : actions.update(task.id, { kind })),

  async cycleStatus(task: Task) {
    const real = await actions.realize(task);
    if (real) await actions.update(real.id, { status: NEXT_STATUS[real.status] ?? Status.StatusTodo });
  },

  /** 사본을 만들고 그 상세를 연다 (제목 · 날짜를 바로 고칠 수 있게). */
  async duplicate(task: Task) {
    try {
      const copy = await api.tasks.duplicate(task.id);
      await data.whenListed(has(copy.id)); // 상세는 목록에 그 업무가 있어야 열린다
      ui.openTask(copy.id);
      toast.show("복제했습니다");
    } catch (e) {
      toast.error(e);
    }
  },

  /** 지운다. 반복 날짜면 scope(이 날만 · 이 날부터 · 모든 반복)만큼 지운다 */
  async remove(task: Task, scope: DeleteScope = "one") {
    if (!(await ok(task.seriesId ? api.tasks.deleteOccurrence(task.id, scope) : api.tasks.delete(task.id)))) return;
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
    editChips(task, (ids) => (ids.includes(chipId) ? ids.filter((id) => id !== chipId) : [...ids, chipId])),

  /** 이름으로 칩을 붙인다. 없는 칩이면 만들어서 붙인다. */
  attachChip: (task: Task, name: string) =>
    editChips(task, async (ids) => {
      const [chipId] = await chipIdsFor([name]);
      return chipId === undefined || ids.includes(chipId) ? ids : [...ids, chipId];
    }),

  /** 색을 골라 칩을 만든다. 같은 이름이 있으면 만들지 않고 알려 준다. */
  async createChip(name: string, hue: number): Promise<boolean> {
    if (data.findChip(name)) {
      toast.show("이미 있는 태그입니다", true);
      return false;
    }
    return ok(api.chips.ensure(name, hue));
  },

  setChipHue: (chip: Chip, hue: number) => (chip.hue === hue ? Promise.resolve(true) : ok(api.chips.setHue(chip.id, hue))),

  async removeChip(chip: Chip) {
    if (!(await ok(api.chips.delete(chip.id)))) return;
    ui.chipIds = ui.chipIds.filter((id) => id !== chip.id);
    toast.show(`「${chip.name}」 태그를 지웠습니다`);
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
      ui.chipIds = [];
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
