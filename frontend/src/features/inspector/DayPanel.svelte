<!-- 고른 날짜의 정리: 일정, 기한 지남(오늘만), 할 일, 완료. 반복은 원본을 그 날짜로 펼쳐 함께 넣는다 -->
<script lang="ts">
  import { addDays, toDate, weekdayName, weekStart, type ISODate } from "$lib/core/dates";
  import { laneOrder } from "$lib/core/layout";
  import { expandSeries, itemKey } from "$lib/core/repeat";
  import { calendarItems, summarizeDay, filterTasks } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import ChipPill from "$lib/ui/ChipPill.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import { canDropToInbox, inboxDrop } from "./inboxDrop";
  import TaskRow from "./TaskRow.svelte";

  interface Props {
    day: ISODate;
  }
  let { day }: Props = $props();

  const date = $derived(toDate(day));
  const tasks = $derived(filterTasks(data.tasks, ui));
  const series = $derived(filterTasks(data.series, ui));
  // 반복 날짜: 이날에 걸치는 것. 오늘을 볼 때는 기한 지남을 셀 수 있게 첫 반복 날짜부터 펼친다 (끝내지 않은 지난 날짜는 모두 기한 지남).
  const from = $derived(day === clock.today ? series.reduce((min, s) => (s.start < min ? s.start : min), day) : day);
  const all = $derived([...tasks, ...expandSeries(series, data.tasks, from, day, data.isOffDay)]);
  const summary = $derived(summarizeDay(all, day, clock.today));
  // 목록은 달력의 그 날짜 칸에 보이는 위에서 아래 순서를 따른다. 달력(MonthGrid)이 그 주에 그리는 것과 같은 목록으로 줄을 다시 배정해 쓴다.
  const ws = $derived(weekStart(day, prefs.weekFirst));
  const order = $derived.by(() => {
    return laneOrder([...calendarItems(tasks), ...expandSeries(series, data.tasks, ws, addDays(ws, 6), data.isOffDay)], ws, itemKey);
  });
  const groups = $derived(
    [
      { name: "일정", tone: "", tasks: [...summary.events].sort(order) },
      { name: "기한 지남", tone: "late", tasks: summary.overdue },
      { name: "할 일", tone: "", tasks: [...summary.todo].sort(order) },
      { name: "완료", tone: "finished", tasks: [...summary.done].sort(order) },
    ].filter((g) => g.tasks.length > 0),
  );
</script>

<header class="panel-head">
  <b>{date.getMonth() + 1}월 {date.getDate()}일</b>
  <span>{weekdayName(day)}요일</span>
  {#if day === clock.today}<ChipPill hue={285}>오늘</ChipPill>{/if}
  <span class="spacer"></span>
  <IconButton icon="plus" title="이 날짜에 추가" onclick={() => actions.createAt(day)} />
</header>

<div class="panel-list">
  {#each groups as group (group.name)}
    <div class="label {group.tone}">{group.name}<i>{group.tasks.length}</i></div>
    {#each group.tasks as task (itemKey(task))}
      <TaskRow {task} />
    {/each}
  {:else}
    <div class="panel-empty">비어 있는 날</div>
  {/each}
</div>

<!-- 날짜가 있는 업무를 끄는 동안에만 나타난다 -->
{#if drag.moving && canDropToInbox()}
  <div class="dropzone" class:over={drag.overInbox} use:inboxDrop>날짜 미정으로 옮기기</div>
{/if}

<style>
  .label {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 22px 12px 6px;
    font-size: 12.5px;
    /* 줄 높이를 정수로 둔다. 물려받은 1.55배(19.375px)면 아래 카드들이 소수 자리에 놓여 제목이 1px 위로 뜬다 */
    line-height: 19px;
    font-weight: 600;
    color: var(--tx-3);
  }
  .label:first-child {
    margin-top: 4px;
  }
  .label i {
    font-style: normal;
    font-weight: 400;
  }
  .label.late {
    color: var(--red);
  }
  .label.finished {
    color: var(--green-tx);
  }
  .dropzone {
    position: absolute;
    left: 14px;
    right: 14px;
    bottom: 14px;
    display: grid;
    place-items: center;
    height: 72px;
    border: 1.5px dashed oklch(0.8 0.08 285);
    border-radius: 14px;
    background: rgb(255 255 255 / 0.94);
    color: var(--ac);
    font-size: 13.5px;
    font-weight: 600;
  }
  .dropzone.over {
    background: var(--ac-soft);
  }
</style>
