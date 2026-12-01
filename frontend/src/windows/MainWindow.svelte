<!-- 본 창: 왼쪽 메뉴 + 달력 -->
<script lang="ts">
  import { onMount } from "svelte";
  import { EVENTS, onEvent } from "$lib/api/events";
  import { data } from "$lib/state/data.svelte";
  import Toast from "$lib/ui/Toast.svelte";
  import CalendarView from "$features/calendar/CalendarView.svelte";
  import Sidebar from "./Sidebar.svelte";

  let calendar: ReturnType<typeof CalendarView> | undefined = $state();

  onMount(() => {
    data.start();
    return onEvent(EVENTS.quickFocus, () => calendar?.focusQuickAdd());
  });
</script>

<div class="app">
  <Sidebar />
  <main class="card">
    <CalendarView bind:this={calendar} />
  </main>
</div>
<Toast />

<style>
  .app {
    display: grid;
    grid-template-columns: 236px minmax(0, 1fr);
    height: 100%;
    padding: 10px 10px 10px 0;
    background: var(--canvas-gradient);
  }
  .card {
    display: flex;
    min-width: 0;
    min-height: 0;
    border-radius: var(--r-lg);
    background: var(--surface);
    box-shadow: var(--shadow-card);
    overflow: hidden;
  }
</style>
