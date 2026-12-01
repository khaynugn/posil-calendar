<script lang="ts">
  import type { Task } from "$lib/api";
  import { md, toDate, weekday, type ISODate } from "$lib/core/dates";
  import { holidayName } from "$lib/core/holidays";
  import { data } from "$lib/state/data.svelte";
  import TaskBar from "./TaskBar.svelte";
  import type { WeekModel } from "./weekModel";

  interface Props {
    week: WeekModel<Task>;
    /** 보고 있는 달 (그 달의 1일) */
    month: ISODate;
    today: ISODate;
  }
  let { week, month, today }: Props = $props();

  const inMonth = (d: ISODate) => d.slice(0, 7) === month.slice(0, 7);
  // 달이 바뀌는 날은 "1/1" 처럼 달까지 적는다.
  const dayLabel = (d: ISODate) => (d.endsWith("-01") ? md(d) : String(toDate(d).getDate()));
</script>

<div class="week">
  <div class="days">
    {#each week.days as day (day.date)}
      {@const holiday = holidayName(day.date)}
      <div
        class="day"
        class:out={!inMonth(day.date)}
        class:today={day.date === today}
        class:sat={weekday(day.date) === 6}
        class:sun={weekday(day.date) === 0 || holiday !== ""}
      >
        <span class="num">{dayLabel(day.date)}</span>
        {#if holiday}<span class="holiday">{holiday}</span>{/if}
        {#if day.hidden}<span class="more">+{day.hidden}</span>{/if}
      </div>
    {/each}
  </div>

  <div class="bars">
    {#each week.connectors as c (c.item.id)}
      {@const hue = data.hueOf(c.item)}
      <i
        class="connector"
        class:plain={hue === undefined}
        class:flat-left={c.flatLeft}
        class:flat-right={c.flatRight}
        style:grid-column="{c.col + 1} / span {c.span}"
        style:grid-row={c.lane + 1}
        style:--h={hue}
      ></i>
    {/each}
    {#each week.pieces as piece (`${piece.item.id}:${piece.col}`)}
      <TaskBar {piece} />
    {/each}
  </div>
</div>

<style>
  .week {
    position: relative;
    flex: 1 0 118px;
    border-top: 1px solid var(--line);
  }
  .days {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
  }
  .day {
    position: relative;
    padding: 8px 10px;
    border-right: 1px solid var(--line-soft);
  }
  .day:last-child {
    border-right: 0;
  }
  .num {
    display: inline-grid;
    place-items: center;
    min-width: 26px;
    height: 26px;
    padding: 0 7px;
    border-radius: 13px;
    font-size: 13px;
    font-weight: 500;
    color: var(--tx-2);
  }
  .sat .num {
    color: var(--sat);
  }
  .sun .num,
  .holiday {
    color: var(--sun);
  }
  .out .num,
  .out .holiday {
    opacity: 0.4;
  }
  .today .num {
    background: var(--ac);
    color: #fff;
    font-weight: 700;
    opacity: 1;
  }
  .holiday {
    margin-left: 3px;
    font-size: 12px;
  }
  .more {
    position: absolute;
    top: 11px;
    right: 11px;
    font-size: 12px;
    color: var(--tx-3);
  }

  .bars {
    position: absolute;
    left: 0;
    right: 0;
    top: var(--bars-top);
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    grid-auto-rows: var(--bar-h);
    row-gap: var(--bar-gap);
  }
  /* 쉬는 날을 건너뛴 자리를 잇는 가는 선 */
  .connector {
    align-self: center;
    height: 3px;
    margin: 0 5px;
    border-radius: 2px;
    background: oklch(0.89 0.065 var(--h, 285));
  }
  .connector.plain {
    background: var(--fill-strong);
  }
  .connector.flat-left {
    margin-left: 0;
  }
  .connector.flat-right {
    margin-right: 0;
  }
</style>
