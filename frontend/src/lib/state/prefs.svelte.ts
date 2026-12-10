import { api, type BackupInfo, type Settings } from "$lib/api";
import { EVENTS, onEvent } from "$lib/api/events";
import { diffDays, fmt, type WeekFirst } from "$lib/core/dates";
import { clock } from "./clock.svelte";
import { toast } from "./toast.svelte";

/** 백업한 지 이만큼 지나면 경고로 보여 준다 (자동 백업은 하루 한 번) */
const BACKUP_STALE_DAYS = 7;

// 저장된 값을 읽어 오기 전에 잠깐 쓰는 값. Go 쪽 기본값(internal/domain/settings.go)과 같게 둔다.
const BEFORE_LOAD: Settings = {
  weekFirst: 0,
  offWeekdays: [0, 6],
  holidaysOff: true,
  hotkey: "Alt+`",
  closeToTray: true,
  autoStart: false,
  startHidden: true,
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

  /** 마지막 백업에서 지난 날 수. 백업이 없으면 Infinity */
  backupAge = $derived.by(() => {
    const at = new Date(this.backup.lastAt);
    return this.backup.lastAt && !Number.isNaN(at.getTime()) ? diffDays(fmt(at), clock.today) : Infinity;
  });
  /** 백업이 없거나 오래됐다. 왼쪽 메뉴의 주황 점과 설정 화면의 마지막 백업 줄이 같이 쓴다 */
  backupStale = $derived(this.backupAge > BACKUP_STALE_DAYS);

  /** 주 시작 요일: 0 = 일요일, 1 = 월요일 */
  weekFirst = $derived<WeekFirst>(this.settings.weekFirst === 1 ? 1 : 0);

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
