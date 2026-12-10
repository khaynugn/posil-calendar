<!-- 설정. 값을 바꾸면 바로 저장된다. 맨 아래에 앱 버전과 저장소 링크를 둔다 -->
<script lang="ts">
  import { cubicOut } from "svelte/easing";
  import { api } from "$lib/api";
  import { dayAndTime, weekdayOrder, WEEKDAYS } from "$lib/core/dates";
  import { hotkeyFromEvent, hotkeyKeys } from "$lib/core/hotkey";
  import { isMac } from "$lib/core/platform";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import Button from "$lib/ui/Button.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import Segmented from "$lib/ui/Segmented.svelte";
  import Switch from "$lib/ui/Switch.svelte";

  const WEEK_FIRST = [
    { value: 0, label: "일" },
    { value: 1, label: "월" },
  ];

  const REPO_URL = "https://github.com/khaynugn/posil-calendar";
  const CLOSE_TO_TRAY = isMac ? "창을 닫으면 메뉴 막대로" : "창을 닫으면 트레이로";
  const AUTO_START = isMac ? "로그인 시 실행" : "Windows 시작 시 실행";
  const START_HIDDEN = isMac ? "메뉴 막대에서 실행" : "트레이에서 실행";

  /**
   * 딸린 설정 줄이 서서히 펼쳐지고 접힌다 (왼쪽 메뉴 좁히기와 같은 0.24초).
   * 줄에 min-height 가 있어 svelte 의 slide 로는 0 까지 줄지 않으므로 min-height 를 풀고 높이를 직접 바꾼다.
   */
  function unfold(node: HTMLElement) {
    const height = node.offsetHeight;
    return { duration: 240, easing: cubicOut, css: (t: number) => `min-height: 0; height: ${t * height}px; overflow: hidden; opacity: ${t};` };
  }

  const offWeekdays = $derived(prefs.settings.offWeekdays ?? []);
  const lastBackup = $derived(dayAndTime(prefs.backup.lastAt, clock.today));

  /** 쉬는 요일 하나를 켜고 끈다. */
  function toggleOffDay(day: number) {
    const next = offWeekdays.includes(day) ? offWeekdays.filter((d) => d !== day) : [...offWeekdays, day];
    prefs.update({ offWeekdays: next.sort((a, b) => a - b) });
  }

  /** 단축키를 바꾸는 중: 다음에 누르는 조합을 새 단축키로 삼는다. */
  let recording = $state(false);

  async function onkeydown(e: KeyboardEvent) {
    if (!recording) return;
    // 누른 키가 검색(Ctrl K) 같은 다른 단축키로 새지 않게 한다.
    e.preventDefault();
    e.stopPropagation();
    if (e.key === "Escape") {
      recording = false;
      return;
    }
    const result = hotkeyFromEvent(e);
    if (!result.ok) {
      if (result.reason === "need-modifier") toast.show(isMac ? "Cmd · Option · Control 중 하나와 함께 눌러 주세요" : "Ctrl · Alt · Win 중 하나와 함께 눌러 주세요", true);
      if (result.reason === "too-common") toast.show(`다른 프로그램이 흔히 쓰는 조합입니다. 보조 키를 두 개 눌러 주세요 (예: ${isMac ? "Control + Option + K" : "Ctrl + Alt + K"})`, true);
      if (result.reason === "unsupported") toast.show("글자 · 숫자 · F1~F12 · Space · ` 만 쓸 수 있습니다", true);
      return;
    }
    recording = false;
    if (result.hotkey === prefs.settings.hotkey) return;
    if (await prefs.update({ hotkey: result.hotkey })) toast.show("단축키를 바꿨습니다");
  }
</script>

<svelte:window onkeydowncapture={onkeydown} />

<section class="view">
  <header class="head"><h2>설정</h2></header>

  <div class="scroll">
    <div class="settings">
      <h3>일반</h3>
      <div class="box">
        <div class="row">
          <span>주 시작</span>
          <span class="push"><Segmented options={WEEK_FIRST} value={prefs.weekFirst} onchange={(weekFirst) => prefs.update({ weekFirst })} /></span>
        </div>
        <!-- 쉬는 날: 매일 반복이 건너뛰고, 아래 스위치를 켜면 막대에서 비운다 -->
        <div class="row">
          <span>쉬는 요일</span>
          <span class="push days" role="group" aria-label="쉬는 요일">
            {#each weekdayOrder(prefs.weekFirst) as day (day)}
              <button type="button" class="day" aria-pressed={offWeekdays.includes(day)} onclick={() => toggleOffDay(day)}>{WEEKDAYS[day]}</button>
            {/each}
          </span>
        </div>
        <div class="row">
          <span>공휴일에 쉼</span>
          <span class="push">
            <Switch label="공휴일에 쉼" checked={prefs.settings.holidaysOff} onchange={(holidaysOff) => prefs.update({ holidaysOff })} />
          </span>
        </div>
        <div class="row">
          <span>빠른 입력 단축키</span>
          <span class="value">
            {#if recording}
              <span class="recording">새 단축키를 누르세요</span>
            {:else}
              {#each hotkeyKeys(prefs.settings.hotkey) as key (key)}<kbd>{key}</kbd>{/each}
            {/if}
          </span>
          <Button onclick={() => (recording = !recording)}>{recording ? "취소" : "변경"}</Button>
        </div>
        <div class="row">
          <span>아침 요약</span>
          <span class="value">켤 때</span>
          <Switch label="아침 요약" checked={prefs.settings.dueReminder} onchange={(dueReminder) => prefs.update({ dueReminder })} />
        </div>
        <div class="row">
          <span>{CLOSE_TO_TRAY}</span>
          <span class="push">
            <Switch label={CLOSE_TO_TRAY} checked={prefs.settings.closeToTray} onchange={(closeToTray) => prefs.update({ closeToTray })} />
          </span>
        </div>
        <div class="row">
          <span>{AUTO_START}</span>
          <span class="push">
            <Switch label={AUTO_START} checked={prefs.settings.autoStart} onchange={(autoStart) => prefs.update({ autoStart })} />
          </span>
        </div>
        <!-- 함께 실행될 때 창 없이 시작할지. 자동 실행을 켰을 때만 뜻이 있어서 그때만 펼쳐 보인다 -->
        {#if prefs.settings.autoStart}
          <div class="row" transition:unfold>
            <span>{START_HIDDEN}</span>
            <span class="push">
              <Switch label={START_HIDDEN} checked={prefs.settings.startHidden} onchange={(startHidden) => prefs.update({ startHidden })} />
            </span>
          </div>
        {/if}
      </div>

      <h3>백업</h3>
      <div class="box">
        <div class="row">
          <span>마지막 백업</span>
          <span class="value" class:stale={prefs.backupStale}>
            {#if prefs.backupStale}<Icon name="important" size={15} />{/if}
            {lastBackup || "없음"}{#if lastBackup && prefs.backupStale}&nbsp;({prefs.backupAge}일 지남){/if}
          </span>
        </div>
        <div class="row">
          <span>백업</span>
          <span class="push"><Button primary onclick={() => actions.backupNow()}>새 파일로 저장</Button></span>
        </div>
        <div class="row">
          <span>백업 폴더</span>
          <span class="value path" title={prefs.backup.dir}>{prefs.backup.dir}</span>
          <Button onclick={() => actions.openBackupFolder()}>폴더 열기</Button>
          <Button onclick={() => actions.chooseBackupFolder()}>변경</Button>
        </div>
        <div class="row">
          <span>복원</span>
          <span class="push"><Button onclick={() => actions.restore()}>백업 파일 선택</Button></span>
        </div>
        <div class="row">
          <span>매일 자동 백업</span>
          <span class="value">18:00</span>
          <Switch label="매일 자동 백업" checked={prefs.settings.autoBackup} onchange={(autoBackup) => prefs.update({ autoBackup })} />
        </div>
        <div class="row">
          <span>내보내기</span>
          <span class="push"><Button onclick={() => actions.exportTasks("csv")}>CSV</Button></span>
          <Button onclick={() => actions.exportTasks("json")}>JSON</Button>
        </div>
      </div>

      <p class="about">포실 캘린더 {__APP_VERSION__} · <button type="button" class="link" onclick={() => api.openURL(REPO_URL).catch((e) => toast.error(e))}>GitHub</button></p>
    </div>
  </div>
</section>

<style>
  .view {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }
  .head {
    flex: none;
    display: flex;
    align-items: center;
    height: 88px;
    padding: 0 32px;
  }
  h2 {
    margin: 0;
    font-size: 24px;
    font-weight: 700;
  }
  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 0 18px 24px;
  }
  .settings {
    max-width: 700px;
    margin: 0 auto;
    padding: 0 10px 40px;
  }
  h3 {
    margin: 34px 8px 10px;
    font-size: 12.5px;
    /* 정수 줄 높이: 물려받은 1.55 면 19.375px 이 되어 아래 줄들이 모두 소수 자리에 놓여 글자가 0.5 ~ 1px 흔들린다 */
    line-height: 19px;
    font-weight: 600;
    color: var(--tx-3);
  }
  h3:first-child {
    margin-top: 4px;
  }
  .box {
    border-radius: var(--r-lg);
    box-shadow: inset 0 0 0 1px var(--line);
  }
  /*
    한 줄: 왼쪽에 이름, 오른쪽 끝에 값과 버튼.
    선 사이에 보이는 자리가 58px(짝수)이어야 12px 높이의 한글이 위아래 같은 여백으로 가운데에 온다.
    첫 줄 위 · 마지막 줄 아래 1px 은 .box 테두리가 덮으므로 투명한 선으로 그만큼 비워 둔다 (마지막 줄은 위아래 선이 둘이라 1px 더 높다).
  */
  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 59px;
    padding: 0 16px 0 22px;
    border-top: 1px solid var(--line);
    line-height: 20px;
  }
  .row:first-child {
    border-top-color: transparent;
  }
  .row:last-child {
    min-height: 60px;
    border-bottom: 1px solid transparent;
  }
  .row > :first-child {
    flex: none;
  }
  /* 값(또는 값이 없을 때의 첫 버튼)부터 오른쪽으로 밀어 붙인다 */
  .value,
  .push {
    margin-left: auto;
  }
  .push {
    display: inline-flex;
  }
  .value {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    min-width: 0;
    padding-right: 6px;
    font-size: 14px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .path {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    font-family: Consolas, "Malgun Gothic", monospace;
    font-size: 13px;
  }
  kbd {
    padding: 5px 7px;
    border-radius: 6px;
    background: var(--fill);
    font: inherit;
    font-size: 12px;
    line-height: 1;
  }
  /* 쉬는 요일 버튼: 고른 요일은 강조색으로 칠한다 */
  .days {
    gap: 4px;
  }
  .day {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1px var(--line);
    font-size: 13px;
    color: var(--tx-2);
    /* 누르고 풀 때 색이 서서히 바뀐다 (스위치와 같은 빠르기) */
    transition:
      background-color var(--slide),
      box-shadow var(--slide),
      color var(--slide);
  }
  .day:hover {
    background: var(--fill);
  }
  .day[aria-pressed="true"] {
    background: var(--ac-soft);
    box-shadow: none;
    color: var(--ac);
    font-weight: 700;
  }
  /* 백업이 없거나 오래됐으면 느낌표를 붙여 알린다 (왼쪽 메뉴 톱니바퀴의 주황 점과 같은 기준) */
  .stale :global(svg) {
    color: var(--amber);
  }
  .about {
    margin: 28px 8px 0;
    font-size: 12.5px;
    color: var(--tx-3);
  }
  .link {
    color: var(--tx-2);
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .link:hover {
    color: var(--ac);
  }
  .recording {
    color: var(--ac);
    font-weight: 600;
  }
</style>
