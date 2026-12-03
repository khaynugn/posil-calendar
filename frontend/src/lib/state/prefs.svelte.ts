import { api, type BackupInfo, type Settings } from "$lib/api";
import { EVENTS, onEvent } from "$lib/api/events";
import type { WeekFirst } from "$lib/core/dates";
import { toast } from "./toast.svelte";

// 저장된 값을 읽어 오기 전에 잠깐 쓰는 값. Go 쪽 기본값(internal/domain/settings.go)과 같게 둔다.
const BEFORE_LOAD: Settings = {
  weekFirst: 0,
  offWeekdays: [0, 6],
  holidaysOff: true,
  skipOffDays: false,
  hotkey: "Alt+`",
  closeToTray: true,
  autoStart: false,
  autoBackup: true,
  dueReminder: true,
  backupDir: "",
};

/**
 * 사용자 설정과 백업 상태. 기준은 Go 가 저장한 값이다.
 * 화면 조각은 값을 직접 적지 말고 여기서 읽고, 바꿀 때는 update 를 부른다.
 */
class PrefsState {
  settings = $state<Settings>(BEFORE_LOAD);
  /** 백업 폴더와 마지막 백업 시각 */
  backup = $state<BackupInfo>({ dir: "", lastAt: "" });

  /** 주 시작 요일: 0 = 일요일, 1 = 월요일 */
  weekFirst = $derived<WeekFirst>(this.settings.weekFirst === 1 ? 1 : 0);
  /** 막대에서 쉬는 날을 비울지 */
  skipOffDays = $derived(this.settings.skipOffDays);

  /** 창이 뜰 때 한 번 부른다. */
  async start() {
    onEvent(EVENTS.settingsChanged, () => this.reloadSettings());
    onEvent(EVENTS.backupChanged, () => this.reloadBackup());
    await Promise.all([this.reloadSettings(), this.reloadBackup()]);
  }

  /** 설정의 일부를 바꾼다. 거절되면(다른 프로그램이 쓰는 단축키 등) 알림을 띄우고 false 를 돌려준다. */
  async update(patch: Partial<Settings>): Promise<boolean> {
    try {
      await api.settings.set({ ...this.settings, ...patch });
      return true;
    } catch (e) {
      toast.error(e);
      return false;
    }
  }

  async reloadSettings() {
    try {
      this.settings = await api.settings.get();
    } catch (e) {
      toast.error(e);
    }
  }

  async reloadBackup() {
    try {
      this.backup = await api.backup.info();
    } catch (e) {
      toast.error(e);
    }
  }
}

export const prefs = new PrefsState();
