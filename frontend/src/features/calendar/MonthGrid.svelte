<!--
  월 달력. 막대를 끌어 다른 날짜로 옮기거나 끝을 끌어 기간을 조절할 수 있다.
  어느 날짜 위인지는 주 한 줄의 위치로 계산한다 (막대가 날짜 칸을 덮고 있어도 되도록).
-->
<script lang="ts">
  import type { Task } from "$lib/api";
  import { addDays, monthWeeks, weekdayOrder, WEEKDAYS, type ISODate } from "$lib/core/dates";
  import { movedRange, resizedRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import WeekRow from "./WeekRow.svelte";
  import { BAR, buildWeek, lanesThatFit, MIN_WEEK_HEIGHT } from "./weekModel";

  interface Props {
    /** 보고 있는 달 (그 달의 1일) */
    month: ISODate;
    /** 달력에 그릴 업무 · 일정 (걸러 보기를 거친 것) */
    tasks: Task[];
  }
  let { month, tasks }: Props = $props();

  let grid: HTMLDivElement | undefined = $state();
  let gridHeight = $state(0);

  const isOff = $derived(prefs.skipOffDays ? data.isOffDay : () => false);
  const weekStarts = $derived(monthWeeks(month, prefs.weekFirst));
  // 창 높이에 따라 한 주에 그릴 수 있는 줄 수가 달라진다. 넘치는 것은 날짜 옆 "+N" 으로 표시된다.
  const maxLanes = $derived(lanesThatFit(gridHeight / weekStarts.length));
  // 기간을 조절하는 동안에는 저장 전이라도 끌고 있는 기간으로 그려 보여 준다.
  const shown = $derived.by(() => {
    const r = drag.resizing;
    return r ? tasks.map((t) => (t.id === r.id ? { ...t, start: r.start, due: r.due } : t)) : tasks;
  });
  const weeks = $derived(weekStarts.map((ws) => buildWeek(shown, ws, maxLanes, isOff)));

  /** 화면 좌표가 어느 날짜 위인지. 달력 밖이면 null */
  function dateAt(x: number, y: number): ISODate | null {
    for (const week of grid?.querySelectorAll<HTMLElement>("[data-ws]") ?? []) {
      const box = week.getBoundingClientRect();
      if (y < box.top || y >= box.bottom || x < box.left || x >= box.right) continue;
      return addDays(week.dataset.ws ?? "", Math.min(6, Math.floor((x - box.left) / (box.width / 7))));
    }
    return null;
  }

  /* 옮기기: 막대나 오른쪽 칸의 줄을 끌어다 날짜에 놓는다 */

  function ondragover(e: DragEvent) {
    const moving = drag.moving;
    if (!moving) return;
    const date = dateAt(e.clientX, e.clientY);
    if (!date) return drag.hover(null);
    e.preventDefault(); // 여기에 놓을 수 있다고 브라우저에 알린다
    drag.hover(movedRange(moving.task, moving.grab, date));
  }

  function ondragleave(e: DragEvent) {
    if (!(e.relatedTarget instanceof Node) || !grid?.contains(e.relatedTarget)) drag.hover(null);
  }

  function ondrop(e: DragEvent) {
    const moving = drag.moving;
    const target = drag.target;
    if (!moving) return;
    e.preventDefault();
    drag.endMove();
    if (target && (target.start !== moving.task.start || target.due !== moving.task.due)) actions.setRange(moving.task.id, target);
  }

  /* 기간 조절: 막대 끝을 누른 채 움직인다 (누르는 것은 TaskBar, 움직임과 놓기는 창 전체에서 받는다) */

  function onpointermove(e: PointerEvent) {
    const r = drag.resizing;
    if (!r) return;
    const date = dateAt(e.clientX, e.clientY);
    if (!date) return;
    const next = resizedRange(r, r.edge, date);
    if (next.start !== r.start || next.due !== r.due) drag.resizing = { ...r, ...next };
  }

  async function onpointerup() {
    const r = drag.resizing;
    if (!r) return;
    const before = tasks.find((t) => t.id === r.id);
    if (before && (before.start !== r.start || before.due !== r.due)) {
      await actions.setRange(r.id, r);
      // 미리 보기를 걷기 전에 목록을 먼저 새로 읽는다. 그러지 않으면 막대가 잠깐 옛 기간으로 돌아갔다 온다.
      await data.reloadTasks();
    }
    drag.resizing = null;
  }
</script>

<svelte:window {onpointermove} {onpointerup} onpointercancel={onpointerup} />

<div class="calendar" style:--bar-h="{BAR.height}px" style:--bar-gap="{BAR.gap}px" style:--bars-top="{BAR.top}px" style:--week-min="{MIN_WEEK_HEIGHT}px" data-keep-selection>
  <div class="weekdays">
    {#each weekdayOrder(prefs.weekFirst) as day (day)}
      <span class:sat={day === 6} class:sun={day === 0}>{WEEKDAYS[day]}</span>
    {/each}
  </div>
  <!-- 끌어다 놓는 자리는 마우스 전용이다. 키보드로는 상세의 날짜 칸에서 날짜를 바꾼다 -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="grid" class:resizing={drag.resizing !== null} bind:this={grid} bind:clientHeight={gridHeight} {ondragover} {ondragleave} {ondrop}>
    {#each weeks as week (week.ws)}
      <WeekRow {week} {month} today={clock.today} />
    {/each}
  </div>
</div>

<style>
  .calendar {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    flex: 1;
    user-select: none;
  }
  .weekdays {
    flex: none;
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    font-size: 12.5px;
    color: var(--tx-3);
  }
  .weekdays span {
    padding: 0 18px 10px;
  }
  .sat {
    color: var(--sat);
  }
  .sun {
    color: var(--sun);
  }
  .grid {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow-y: auto;
  }
  /* 기간을 조절하는 동안에는 어디에 있든 좌우 조절 커서를 보여 준다 */
  .resizing,
  .resizing :global(*) {
    cursor: ew-resize !important;
  }
</style>
