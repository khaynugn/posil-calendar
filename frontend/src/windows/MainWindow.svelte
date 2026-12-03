<!-- 본 창: 제목 줄, 왼쪽 메뉴, 그리고 고른 화면(달력 · 업무 보고 · 백업과 설정) -->
<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { EVENTS, onEvent } from "$lib/api/events";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Toast from "$lib/ui/Toast.svelte";
  import CalendarView from "$features/calendar/CalendarView.svelte";
  import Inspector from "$features/inspector/Inspector.svelte";
  import ReportView from "$features/report/ReportView.svelte";
  import SettingsView from "$features/settings/SettingsView.svelte";
  import TaskMenu from "$features/taskmenu/TaskMenu.svelte";
  import Sidebar from "./Sidebar.svelte";
  import TitleBar from "./TitleBar.svelte";

  let calendar: ReturnType<typeof CalendarView> | undefined = $state();

  onMount(() => {
    data.start();
    prefs.start();
    const stops = [onEvent(EVENTS.quickFocus, quickAdd), onEvent(EVENTS.showToday, () => ui.goToday())];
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

  /** Esc: 열어 둔 상세를 닫고, 상세가 없으면 날짜 선택을 푼다. */
  function onkeydown(e: KeyboardEvent) {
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
  <div class="body">
    <Sidebar />
    <main class="card" class:split={ui.screen === "calendar" && ui.panelOpen} style:--panel-w="{ui.panelWidth}px">
      {#if ui.screen === "calendar"}
        <CalendarView bind:this={calendar} />
        {#if ui.panelOpen}<Inspector />{/if}
      {:else if ui.screen === "report"}
        <ReportView />
      {:else}
        <SettingsView />
      {/if}
    </main>
  </div>
</div>
<!-- 열 때마다 새로 만든다. 놓일 자리와 "삭제를 한 번 눌렀음"이 앞 메뉴에서 넘어오지 않게 한다 -->
{#if ui.menu}
  {#key ui.menu}
    <TaskMenu menu={ui.menu} />
  {/key}
{/if}
<Toast />

<style>
  .app {
    display: grid;
    grid-template-rows: 52px minmax(0, 1fr);
    height: 100%;
    background: var(--canvas-gradient);
  }
  .body {
    display: grid;
    grid-template-columns: 208px minmax(0, 1fr);
    min-height: 0;
    padding: 0 10px 10px 0;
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
    달력 화면: 달력 | 오른쪽 칸. 오른쪽 칸은 사용자가 정한 너비로 두되 달력에 770px 는 남긴다.
    770px 는 가장 긴 공휴일 이름 "24 부처님오신날" 이 잘리지 않는 너비(768px)에 2px 여유를 둔 값이다
    (WeekRow 의 칸 여백과 맞물린 값. 공휴일 표에 더 긴 이름이 생기면 다시 잰다).
    창의 최소 너비(internal/shell 의 mainMinWidth)도 이 값으로 계산했다.
  */
  .card.split {
    grid-template-columns: minmax(0, 1fr) min(var(--panel-w), 100% - 770px);
  }
</style>
