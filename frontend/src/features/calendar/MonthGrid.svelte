<script lang="ts">
  import type { Task } from "$lib/api";
  import { monthWeeks, weekdayOrder, WEEKDAYS, type ISODate } from "$lib/core/dates";
  import { isOffDay } from "$lib/core/holidays";
  import { clock } from "$lib/state/clock.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import WeekRow from "./WeekRow.svelte";
  import { BAR, buildWeek, lanesThatFit } from "./weekModel";

  interface Props {
    /** 보고 있는 달 (그 달의 1일) */
    month: ISODate;
    tasks: Task[];
  }
  let { month, tasks }: Props = $props();

  let gridHeight = $state(0);

  const isOff = $derived(prefs.skipOffDays ? isOffDay : () => false);
  const weekStarts = $derived(monthWeeks(month, prefs.weekFirst));
  // 창 높이에 따라 한 주에 그릴 수 있는 줄 수가 달라진다. 넘치는 것은 날짜 옆 "+N" 으로 표시된다.
  const maxLanes = $derived(lanesThatFit(gridHeight / weekStarts.length));
  const weeks = $derived(weekStarts.map((ws) => buildWeek(tasks, ws, maxLanes, isOff)));
</script>

<div class="calendar" style:--bar-h="{BAR.height}px" style:--bar-gap="{BAR.gap}px" style:--bars-top="{BAR.top}px">
  <div class="weekdays">
    {#each weekdayOrder(prefs.weekFirst) as day (day)}
      <span class:sat={day === 6} class:sun={day === 0}>{WEEKDAYS[day]}</span>
    {/each}
  </div>
  <div class="grid" bind:clientHeight={gridHeight}>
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
</style>
