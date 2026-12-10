// Go 서비스를 부르는 유일한 통로. 화면의 다른 곳에서는 bindings 를 직접 import 하지 않는다.
// (bindings 는 Go 코드에서 자동으로 만들어진다: wails3 task common:generate:bindings)
import { Browser, Clipboard, Window } from "@wailsio/runtime";
import {
  BackupService,
  CalendarService,
  ChipService,
  ExportService,
  SettingsService,
  TaskService,
  type BackupInfo,
} from "../../../bindings/posil-calendar/internal/service";
import { WindowService } from "../../../bindings/posil-calendar/internal/shell";
import type { Check, Chip, Log, Settings, Task as RawTask, TaskInput, TaskPatch as RawPatch } from "../../../bindings/posil-calendar/internal/domain";

export { Kind, Repeat, Status } from "../../../bindings/posil-calendar/internal/domain";
export type { BackupInfo, Check, Chip, Log, Settings, TaskInput };

/** 업무 한 건. Go 가 보내는 모양에서 딸린 목록의 null 을 빈 배열로 바꾼 것이다. */
export type Task = Omit<RawTask, "chipIds" | "checks" | "logs" | "skips"> & {
  chipIds: number[];
  checks: Check[];
  logs: Log[];
  skips: string[];
};

/** 업무에서 고칠 항목만 담는다. 담지 않은 항목은 그대로 남는다. */
export type TaskPatch = Partial<{ [K in keyof RawPatch]: NonNullable<RawPatch[K]> }>;

/** 내보내기 파일 형식 */
export type ExportFormat = "csv" | "json";

/** 반복 날짜 지우기의 범위: 이 날만 · 이 날부터 · 모든 반복 */
export type DeleteScope = "one" | "following" | "all";

const NO_CHANGE: RawPatch = {
  kind: null,
  title: null,
  start: null,
  due: null,
  time: null,
  dueTime: null,
  status: null,
  important: null,
  holdReason: null,
  repeat: null,
  chipIds: null,
  remind: null,
};

const clean = (t: RawTask): Task => ({ ...t, chipIds: t.chipIds ?? [], checks: t.checks ?? [], logs: t.logs ?? [], skips: t.skips ?? [] });

export const api = {
  tasks: {
    list: async (): Promise<Task[]> => ((await TaskService.List()) ?? []).map(clean),
    create: async (input: TaskInput): Promise<Task> => clean(await TaskService.Create(input)),
    update: (id: number, patch: TaskPatch): Promise<void> => TaskService.Update(id, { ...NO_CHANGE, ...patch }),
    /** 반복 원본(seriesId)의 반복 날짜 date 를 예외 건(실제 업무)으로 만들어 돌려준다. 이미 있으면 그 건 */
    occurrence: async (seriesId: number, date: string): Promise<Task> => clean(await TaskService.Occurrence(seriesId, date)),
    /** 반복 날짜의 예외 건을 scope("one" 이 날만 · "following" 이 날부터 · "all" 모두)만큼 지운다 */
    deleteOccurrence: (id: number, scope: DeleteScope): Promise<void> => TaskService.DeleteOccurrence(id, scope),
    /** 사본을 만들어 돌려준다. 상태는 대기로 돌아가고 반복은 꺼진다. */
    duplicate: async (id: number): Promise<Task> => clean(await TaskService.Duplicate(id)),
    /** 사본을 start ~ due 기간에 만든다. 반복 원본의 id 면 반복 없는 평범한 사본이 생긴다. */
    duplicateTo: (id: number, start: string, due: string): Promise<void> => TaskService.DuplicateTo(id, start, due),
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
  /** 주소를 기본 브라우저로 연다. */
  openURL: (url: string): Promise<void> => Browser.OpenURL(url),
  windows: {
    hideQuick: (): Promise<void> => WindowService.HideQuick(),
    fitQuick: (height: number): Promise<void> => WindowService.FitQuick(height),
    showQuick: (): Promise<void> => WindowService.ShowQuick(),
    // 아래 셋은 이 화면이 떠 있는 창에 대한 것이다 (제목 줄의 창 버튼).
    minimise: (): Promise<void> => Window.Minimise(),
    toggleMaximise: (): Promise<void> => Window.ToggleMaximise(),
    /** 설정에 따라 트레이로 숨거나 프로그램이 끝난다 (internal/shell). */
    close: (): Promise<void> => Window.Close(),
  },
};

/** 오류를 사용자에게 보여 줄 글로 바꾼다. */
export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e));
