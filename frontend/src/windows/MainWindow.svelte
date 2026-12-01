<!-- 본 창: 제목 줄, 왼쪽 메뉴, 달력과 오른쪽 칸 -->
<script lang="ts">
  import { onMount } from "svelte";
  import { EVENTS, onEvent } from "$lib/api/events";
  import { data } from "$lib/state/data.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Toast from "$lib/ui/Toast.svelte";
  import CalendarView from "$features/calendar/CalendarView.svelte";
  import Inspector from "$features/inspector/Inspector.svelte";
  import Sidebar from "./Sidebar.svelte";
  import TitleBar from "./TitleBar.svelte";

  let calendar: ReturnType<typeof CalendarView> | undefined = $state();

  onMount(() => {
    data.start();
    return onEvent(EVENTS.quickFocus, () => calendar?.focusQuickAdd());
  });

  /** 달력과 오른쪽 칸 바깥의 빈 곳을 누르면 날짜 선택이 풀린다. */
  function onclick(e: MouseEvent) {
    if (!ui.day || !(e.target instanceof Element)) return;
    if (e.target.closest("[data-keep-selection], input, button, select, textarea, label")) return;
    ui.clearDay();
  }

  /** Esc: 열어 둔 상세를 닫고, 상세가 없으면 날짜 선택을 푼다. */
  function onkeydown(e: KeyboardEvent) {
    // 팝업 · 검색 · 칩 만들기처럼 Esc 를 먼저 쓴 곳이 있으면 여기서는 아무것도 하지 않는다.
    if (e.key !== "Escape" || e.defaultPrevented) return;
    // 고치던 글 칸이 있으면 먼저 벗어나게 해서 저장되게 한다.
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
    if (ui.taskId !== null) ui.closeTask();
    else if (ui.day) ui.clearDay();
  }
</script>

<svelte:window {onclick} {onkeydown} />

<div class="app">
  <TitleBar onquick={() => calendar?.focusQuickAdd()} />
  <div class="body">
    <Sidebar />
    <main class="card">
      <CalendarView bind:this={calendar} />
      <Inspector />
    </main>
  </div>
</div>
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
    grid-template-columns: 236px minmax(0, 1fr);
    min-height: 0;
    padding: 0 10px 10px 0;
  }
  .card {
    display: grid;
    /* 달력 | 오른쪽 칸 */
    grid-template-columns: minmax(0, 1fr) 348px;
    min-width: 0;
    min-height: 0;
    border-radius: var(--r-lg);
    background: var(--surface);
    box-shadow: var(--shadow-card);
    overflow: hidden;
  }
</style>
