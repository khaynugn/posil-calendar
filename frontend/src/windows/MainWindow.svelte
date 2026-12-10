<!-- 본 창: 제목 줄, 왼쪽 메뉴, 그리고 고른 화면(달력 · 업무 보고 · 백업과 설정) -->
<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { api } from "$lib/api";
  import { EVENTS, onEvent, type ShowTask } from "$lib/api/events";
  import { isMac, primaryOnly } from "$lib/core/platform";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import { CALENDAR_MIN_PX, ui } from "$lib/state/ui.svelte";
  import Toast from "$lib/ui/Toast.svelte";
  import Tooltip from "$lib/ui/Tooltip.svelte";
  import CalendarView from "$features/calendar/CalendarView.svelte";
  import Inspector from "$features/inspector/Inspector.svelte";
  import ReportView from "$features/report/ReportView.svelte";
  import SettingsView from "$features/settings/SettingsView.svelte";
  import DeleteDialog from "$lib/ui/DeleteDialog.svelte";
  import { deleteAsk } from "$lib/state/deleteAsk.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import TaskMenu from "$features/taskmenu/TaskMenu.svelte";
  import DropMenu from "$features/calendar/DropMenu.svelte";
  import Sidebar from "./Sidebar.svelte";
  import TitleBar from "./TitleBar.svelte";

  let calendar: ReturnType<typeof CalendarView> | undefined = $state();

  /*
    오른쪽 칸을 접고 펴는 애니메이션. 칸 자리(격자의 둘째 칸) 너비만 0 과 칸 너비 사이로 바꾸고,
    칸 자체는 늘 제 너비로 그려서 글이 다시 줄 맞춰지지 않고 오른쪽으로 밀려 나가고 들어온다 (본 카드가 넘친 부분을 가린다).
    너비를 끌어 바꾸는 동안에는 바로 따라가야 하므로, 접고 펴는 동안과 밀어 내던 경계를 놓았을 때만 transition 을 건다.
  */
  let cardWidth = $state(0);
  let sliding = $state(false);
  // 달력 자리(CALENDAR_MIN_PX)는 남긴다
  const panelPx = $derived(Math.max(0, Math.min(ui.panelWidth, cardWidth - CALENDAR_MIN_PX)));
  const panelCol = $derived(ui.panelOpen ? (ui.panelPeek ?? panelPx) : 0);
  // 칸 자리가 끌기 없이 바뀌면(접고 펴기, 밀어 내다 놓기) 애니메이션한다. 자리가 그대로면 transitionend 가 오지 않으므로 걸지 않는다
  let lastCol = untrack(() => panelCol);
  let lastPeek = ui.panelPeek;
  let lastOpen = ui.panelOpen;
  $effect.pre(() => {
    if (panelCol !== lastCol && ui.panelPeek === null && (lastPeek !== null || ui.panelOpen !== lastOpen)) sliding = true;
    lastCol = panelCol;
    lastPeek = ui.panelPeek;
    lastOpen = ui.panelOpen;
  });
  const showPanel = $derived(ui.screen === "calendar" && (ui.panelOpen || sliding));

  function endSlide(e: TransitionEvent) {
    if (e.target === e.currentTarget && e.propertyName === "grid-template-columns") sliding = false;
  }

  onMount(() => {
    data.start();
    prefs.start();
    const stops = [
      onEvent(EVENTS.quickFocus, quickAdd),
      onEvent(EVENTS.showToday, () => ui.goToday()),
      onEvent<ShowTask>(EVENTS.showTask, (target) => actions.reveal(target.id, target.date)),
    ];
    return () => stops.forEach((stop) => stop());
  });

  /**
   * 빠른 입력(전역 단축키 · 제목 줄의 번개 버튼).
   * 달력 화면에는 입력 칸이 있으므로 그 칸을 쓰고, 다른 화면에서는 빠른 입력 창을 띄운다.
   */
  function quickAdd() {
    if (ui.screen === "calendar") calendar?.focusQuickAdd();
    else api.windows.showQuick().catch((e) => toast.error(e));
  }

  /** 달력과 오른쪽 칸 바깥의 빈 곳을 누르면 날짜 선택이 풀린다. */
  function onclick(e: MouseEvent) {
    if (ui.screen !== "calendar" || !ui.day) return;
    // 누른 순간의 경로로 판단한다. 날짜 목록의 줄을 누르면 상세가 열리면서 그 줄이 여기 오기 전에 화면에서 빠지는데,
    // e.target.closest 로 보면 떨어져 나간 줄이라 바깥을 누른 것으로 잘못 보고 선택을 풀었다.
    const keep = e.composedPath().some((n) => n instanceof Element && n.matches("[data-keep-selection], input, button, select, textarea, label"));
    if (!keep) ui.clearDay();
  }

  /** 글을 쓰는 칸인지. 그 안의 Delete 는 글자를 지우는 키다 */
  const isTyping = (el: EventTarget | null) =>
    el instanceof HTMLElement && (el.isContentEditable || el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && !["checkbox", "radio", "button"].includes(el.type)));

  /**
   * Esc: 열어 둔 상세를 닫고, 상세가 없으면 날짜 선택을 푼다.
   * Delete: 상세를 열어 둔 업무의 삭제 확인 팝업을 띄운다 (글 칸에서는 글자를 지운다).
   */
  function onkeydown(e: KeyboardEvent) {
    // Ctrl+B(Mac 은 Cmd+B): 왼쪽 메뉴 좁히기 · 펴기. 글 칸 안에서도 된다 (글 칸에 굵게 쓰기가 없다)
    if (primaryOnly(e) && e.key.toLowerCase() === "b") {
      e.preventDefault();
      ui.toggleSide();
      return;
    }
    // Mac 노트북 자판의 delete 는 Backspace 로 들어온다
    if ((e.key === "Delete" || (isMac && e.key === "Backspace")) && !e.defaultPrevented && ui.screen === "calendar" && ui.task && !isTyping(e.target) && !ui.menu && !drag.dropped) {
      e.preventDefault();
      deleteAsk.task(ui.task);
      return;
    }
    // 팝업 · 검색 · 칩 만들기처럼 Esc 를 먼저 쓴 곳이 있으면 여기서는 아무것도 하지 않는다.
    if (e.key !== "Escape" || e.defaultPrevented || ui.screen !== "calendar") return;
    // 고치던 글 칸이 있으면 먼저 벗어나게 해서 저장되게 한다.
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
    if (ui.taskId !== null) ui.closeTask();
    else if (ui.day) ui.clearDay();
  }
</script>

<svelte:window {onclick} {onkeydown} />

<div class="app">
  <TitleBar onquick={quickAdd} />
  <div class="body" class:compact={ui.sideCompact}>
    <Sidebar />
    <main
      class="card"
      class:split={ui.screen === "calendar"}
      class:sliding
      bind:clientWidth={cardWidth}
      style:--panel-px="{panelPx}px"
      style:--panel-col="{panelCol}px"
      ontransitionend={endSlide}
      ontransitioncancel={endSlide}
    >
      {#if ui.screen === "calendar"}
        <CalendarView bind:this={calendar} />
        {#if showPanel}<Inspector />{/if}
      {:else if ui.screen === "report"}
        <ReportView />
      {:else}
        <SettingsView />
      {/if}
    </main>
  </div>
</div>
<!-- 열 때마다 새로 만든다. 놓일 자리가 앞 메뉴에서 넘어오지 않게 한다 -->
{#if ui.menu}
  {#key ui.menu}
    <TaskMenu menu={ui.menu} />
  {/key}
{/if}
{#if drag.dropped}
  {#key drag.dropped}
    <DropMenu dropped={drag.dropped} />
  {/key}
{/if}
{#if deleteAsk.current}
  <DeleteDialog ask={deleteAsk.current} onclose={() => deleteAsk.close()} />
{/if}
<Toast />
<Tooltip />

<style>
  .app {
    display: grid;
    grid-template-rows: 52px minmax(0, 1fr);
    height: 100%;
    background: var(--canvas-gradient);
  }
  /* 왼쪽 메뉴 208px. 좁히면 아이콘 줄 56px 로 바뀐다 */
  .body {
    display: grid;
    grid-template-columns: 208px minmax(0, 1fr);
    min-height: 0;
    padding: 0 10px 10px 0;
    transition: grid-template-columns var(--slide);
  }
  .body.compact {
    grid-template-columns: 56px minmax(0, 1fr);
  }
  .card {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    min-width: 0;
    min-height: 0;
    border-radius: var(--r-lg);
    background: var(--surface);
    box-shadow: var(--shadow-card);
    overflow: hidden;
  }
  /*
    달력 화면: 달력 | 오른쪽 칸. 오른쪽 칸은 사용자가 정한 너비로 두되 달력 자리(CALENDAR_MIN_PX)는 남긴다.
    칸 너비(--panel-px)는 위 스크립트의 panelPx 가 계산하고, 접을 때 칸 자리(--panel-col)만 0 이 된다.
    접혀 있어도 칸 자리를 두 칸으로 둔다: 칸 수가 같아야 너비가 애니메이션된다.
  */
  .card.split {
    grid-template-columns: minmax(0, 1fr) var(--panel-col);
  }
  .card.sliding {
    transition: grid-template-columns var(--slide);
  }
</style>
