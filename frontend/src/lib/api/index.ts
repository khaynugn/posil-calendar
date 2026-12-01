// Go 서비스를 부르는 유일한 통로. 화면의 다른 곳에서는 bindings 를 직접 import 하지 않는다.
// (bindings 는 Go 코드에서 자동으로 만들어진다: wails3 task common:generate:bindings)
import { Window } from "@wailsio/runtime";
import { ChipService, TaskService } from "../../../bindings/work-planner/internal/service";
import { WindowService } from "../../../bindings/work-planner/internal/shell";
import type { Check, Chip, Log, Task as RawTask, TaskInput, TaskPatch as RawPatch } from "../../../bindings/work-planner/internal/domain";

export { Kind, Priority, Repeat, Status } from "../../../bindings/work-planner/internal/domain";
export type { Check, Chip, Log, TaskInput };

/** 업무 · 일정 한 건. Go 가 보내는 모양에서 딸린 목록의 null 을 빈 배열로 바꾼 것이다. */
export type Task = Omit<RawTask, "chipIds" | "checks" | "logs"> & {
  chipIds: number[];
  checks: Check[];
  logs: Log[];
};

/** 업무에서 고칠 항목만 담는다. 담지 않은 항목은 그대로 남는다. */
export type TaskPatch = Partial<{ [K in keyof RawPatch]: NonNullable<RawPatch[K]> }>;

const NO_CHANGE: RawPatch = { title: null, start: null, due: null, time: null, status: null, priority: null, holdReason: null, chipIds: null };

const clean = (t: RawTask): Task => ({ ...t, chipIds: t.chipIds ?? [], checks: t.checks ?? [], logs: t.logs ?? [] });

export const api = {
  tasks: {
    list: async (): Promise<Task[]> => ((await TaskService.List()) ?? []).map(clean),
    create: async (input: TaskInput): Promise<Task> => clean(await TaskService.Create(input)),
    update: (id: number, patch: TaskPatch): Promise<void> => TaskService.Update(id, { ...NO_CHANGE, ...patch }),
    delete: (id: number): Promise<void> => TaskService.Delete(id),
    addCheck: (taskId: number, text: string): Promise<void> => TaskService.AddCheck(taskId, text),
    setCheckDone: (checkId: number, done: boolean): Promise<void> => TaskService.SetCheckDone(checkId, done),
    deleteCheck: (checkId: number): Promise<void> => TaskService.DeleteCheck(checkId),
    /** 오늘 날짜로 메모를 남긴다. */
    addLog: (taskId: number, text: string): Promise<void> => TaskService.AddLog(taskId, text),
    deleteLog: (logId: number): Promise<void> => TaskService.DeleteLog(logId),
  },
  chips: {
    list: async (): Promise<Chip[]> => (await ChipService.List()) ?? [],
    /** 같은 이름의 칩이 있으면 그것을, 없으면 새로 만들어 돌려준다. */
    ensure: (name: string, hue: number): Promise<Chip> => ChipService.Ensure(name, hue),
    delete: (id: number): Promise<void> => ChipService.Delete(id),
  },
  windows: {
    hideQuick: (): Promise<void> => WindowService.HideQuick(),
    showQuick: (): Promise<void> => WindowService.ShowQuick(),
    showMain: (): Promise<void> => WindowService.ShowMain(),
    // 아래 셋은 이 화면이 떠 있는 창에 대한 것이다 (제목 줄의 창 버튼).
    minimise: (): Promise<void> => Window.Minimise(),
    toggleMaximise: (): Promise<void> => Window.ToggleMaximise(),
    /** 본 창은 닫아도 끝나지 않고 트레이로 숨는다 (internal/shell). */
    close: (): Promise<void> => Window.Close(),
  },
};

/** 오류를 사용자에게 보여 줄 글로 바꾼다. */
export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e));
