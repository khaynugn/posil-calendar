<!-- 고른 날짜의 정리: 일정, 기한 지남(오늘만), 할 일, 완료, 반복 예정 -->
<script lang="ts">
  import { toDate, weekdayName, type ISODate } from "$lib/core/dates";
  import { isActiveOn } from "$lib/core/layout";
  import { itemKey, plannedBetween } from "$lib/core/repeat";
  import { summarizeDay, withChip } from "$lib/core/tasks";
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
  const isOff = $derived(prefs.skipOffDays ? data.isOffDay : () => false);
  const tasks = $derived(withChip(data.tasks, ui.chipId));
  const summary = $derived(summarizeDay(tasks, day, clock.today, isOff));
  // 반복 업무의 앞으로 올 건 중 이날에 걸치는 것 (저장된 것은 지금 건 하나라 위 묶음에는 없다)
  const planned = $derived(plannedBetween(tasks, clock.today, day, day, data.isOffDay).filter((t) => isActiveOn(t, day, isOff)));
  const groups = $derived(
    [
      { name: "일정", tone: "", tasks: summary.events },
      { name: "기한 지남", tone: "late", tasks: summary.overdue },
      { name: "할 일", tone: "", tasks: summary.todo },
      { name: "완료", tone: "finished", tasks: summary.done },
      { name: "예정", tone: "", tasks: planned },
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
