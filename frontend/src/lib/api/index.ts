// Go 서비스를 부르는 유일한 통로. 화면의 다른 곳에서는 bindings 를 직접 import 하지 않는다.
// (bindings 는 Go 코드에서 자동으로 만들어진다: wails3 task common:generate:bindings)
import { Clipboard, Window } from "@wailsio/runtime";
import {
  BackupService,
  CalendarService,
  ChipService,
  ExportService,
  SettingsService,
  TaskService,
  type BackupInfo,
} from "../../../bindings/work-planner/internal/service";
import { WindowService } from "../../../bindings/work-planner/internal/shell";
import type { Check, Chip, Log, Settings, Task as RawTask, TaskInput, TaskPatch as RawPatch } from "../../../bindings/work-planner/internal/domain";

export { Kind, Priority, Repeat, Status } from "../../../bindings/work-planner/internal/domain";
export type { BackupInfo, Check, Chip, Log, Settings, TaskInput };

/** 업무 한 건. Go 가 보내는 모양에서 딸린 목록의 null 을 빈 배열로 바꾼 것이다. */
export type Task = Omit<RawTask, "chipIds" | "checks" | "logs"> & {
  chipIds: number[];
  checks: Check[];
  logs: Log[];
};

/** 업무에서 고칠 항목만 담는다. 담지 않은 항목은 그대로 남는다. */
export type TaskPatch = Partial<{ [K in keyof RawPatch]: NonNullable<RawPatch[K]> }>;

/** 내보내기 파일 형식 */
export type ExportFormat = "csv" | "json";

const NO_CHANGE: RawPatch = {
  kind: null,
  title: null,
  start: null,
  due: null,
  time: null,
  dueTime: null,
  status: null,
  priority: null,
  holdReason: null,
  repeat: null,
  chipIds: null,
};

const clean = (t: RawTask): Task => ({ ...t, chipIds: t.chipIds ?? [], checks: t.checks ?? [], logs: t.logs ?? [] });

export const api = {
  tasks: {
    list: async (): Promise<Task[]> => ((await TaskService.List()) ?? []).map(clean),
    create: async (input: TaskInput): Promise<Task> => clean(await TaskService.Create(input)),
    /** 반복 업무를 끝내서 다음 건이 생겼으면 그 건의 시작일(YYYY-MM-DD)을, 아니면 빈 글자를 돌려준다. */
    update: (id: number, patch: TaskPatch): Promise<string> => TaskService.Update(id, { ...NO_CHANGE, ...patch }),
    /** 사본을 만들어 돌려준다. 상태는 대기로 돌아가고 반복은 꺼진다. */
    duplicate: async (id: number): Promise<Task> => clean(await TaskService.Duplicate(id)),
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
    setHue: (id: number, hue: number): Promise<void> => ChipService.SetHue(id, hue),
    delete: (id: number): Promise<void> => ChipService.Delete(id),
  },
  settings: {
    get: (): Promise<Settings> => SettingsService.Get(),
    /** 설정 전체를 보낸다. 백업 폴더는 이 길로 바뀌지 않는다 (backup.chooseFolder). */
    set: (settings: Settings): Promise<void> => SettingsService.Set(settings),
  },
  // 아래 묶음에서 boolean 을 돌려주는 것은 "사용자가 취소하지 않고 끝까지 했는지"다.
  backup: {
    info: (): Promise<BackupInfo> => BackupService.Info(),
    /** 백업 폴더에 새 파일로 저장하고 그 파일 이름을 돌려준다. */
    now: (): Promise<string> => BackupService.BackupNow(),
    openFolder: (): Promise<void> => BackupService.OpenFolder(),
    chooseFolder: (): Promise<boolean> => BackupService.ChooseFolder(),
    restore: (): Promise<boolean> => BackupService.Restore(),
  },
  export: {
    tasks: (format: ExportFormat): Promise<boolean> => ExportService.ExportTasks(format),
    /** 글을 파일로 저장한다. name 은 처음에 제안할 파일 이름이다. */
    text: (name: string, text: string): Promise<boolean> => ExportService.SaveText(name, text),
  },
  calendar: {
    /** 공휴일: 날짜(YYYY-MM-DD) → 이름 */
    holidays: async (fromYear: number, toYear: number): Promise<Record<string, string>> => {
      const found = (await CalendarService.Holidays(fromYear, toYear)) ?? {};
      return Object.fromEntries(Object.entries(found).filter((entry): entry is [string, string] => entry[1] !== undefined));
    },
  },
  clipboard: {
    setText: (text: string): Promise<void> => Clipboard.SetText(text),
  },
  windows: {
    hideQuick: (): Promise<void> => WindowService.HideQuick(),
    fitQuick: (height: number): Promise<void> => WindowService.FitQuick(height),
    showQuick: (): Promise<void> => WindowService.ShowQuick(),
    showMain: (): Promise<void> => WindowService.ShowMain(),
    // 아래 셋은 이 화면이 떠 있는 창에 대한 것이다 (제목 줄의 창 버튼).
    minimise: (): Promise<void> => Window.Minimise(),
    toggleMaximise: (): Promise<void> => Window.ToggleMaximise(),
    /** 설정에 따라 트레이로 숨거나 프로그램이 끝난다 (internal/shell). */
    close: (): Promise<void> => Window.Close(),
  },
};

/** 오류를 사용자에게 보여 줄 글로 바꾼다. */
export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e));
