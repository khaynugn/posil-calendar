// Go 서비스를 부르는 유일한 통로. 화면의 다른 곳에서는 bindings 를 직접 import 하지 않는다.
// (bindings 는 Go 코드에서 자동으로 만들어진다: wails3 task common:generate:bindings)
import { ChipService, TaskService } from "../../../bindings/work-planner/internal/service";
import { WindowService } from "../../../bindings/work-planner/internal/shell";
import type { Check, Chip, Log, Task as RawTask, TaskInput } from "../../../bindings/work-planner/internal/domain";

export { Kind, Priority, Repeat, Status } from "../../../bindings/work-planner/internal/domain";
export type { Check, Chip, Log, TaskInput };

/** 업무 · 일정 한 건. Go 가 보내는 모양에서 딸린 목록의 null 을 빈 배열로 바꾼 것이다. */
export type Task = Omit<RawTask, "chipIds" | "checks" | "logs"> & {
  chipIds: number[];
  checks: Check[];
  logs: Log[];
};

const clean = (t: RawTask): Task => ({ ...t, chipIds: t.chipIds ?? [], checks: t.checks ?? [], logs: t.logs ?? [] });

export const api = {
  tasks: {
    list: async (): Promise<Task[]> => ((await TaskService.List()) ?? []).map(clean),
    create: async (input: TaskInput): Promise<Task> => clean(await TaskService.Create(input)),
  },
  chips: {
    list: async (): Promise<Chip[]> => (await ChipService.List()) ?? [],
    /** 같은 이름의 칩이 있으면 그것을, 없으면 새로 만들어 돌려준다. */
    ensure: (name: string, hue: number): Promise<Chip> => ChipService.Ensure(name, hue),
  },
  windows: {
    hideQuick: (): Promise<void> => WindowService.HideQuick(),
    showQuick: (): Promise<void> => WindowService.ShowQuick(),
    showMain: (): Promise<void> => WindowService.ShowMain(),
  },
};

/** 오류를 사용자에게 보여 줄 글로 바꾼다. */
export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e));
