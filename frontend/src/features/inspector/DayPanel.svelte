<!-- 고른 날짜의 정리: 일정, 기한 지남(오늘만), 할 일, 완료. 반복은 원본을 그 날짜로 펼쳐 함께 넣는다 -->
<script lang="ts">
  import { flip } from "svelte/animate";
  import { fade } from "svelte/transition";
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
  // 묶음 이름과 줄을 한 목록으로 편다. 한 목록이라야 완료한 줄이 「완료」 묶음으로 옮겨 갈 때 그 자리까지 미끄러져 간다 (animate:flip).
  // 새로 생기는 이름 · 줄은 흐린 데서 또렷해지고 빠지는 것은 흐려진다. 「할 일」이 「완료」로 바뀌는 자리에서 두 이름이 겹쳐 보이지 않게 한다.
  // 이름 칸(task 가 null)과 줄의 key 는 겹치지 않는다. 한 업무는 묶음 하나에만 든다 (summarizeDay).
  const items = $derived(
    groups.flatMap((group) => [{ key: `#${group.name}`, group, task: null }, ...group.tasks.map((task) => ({ key: itemKey(task), group, task }))]),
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
  <!-- 날짜를 바꾸면 목록을 새로 그린다. 두 날짜에 걸친 줄이 새 자리로 미끄러지지 않게 한다 -->
  {#key day}
    {#each items as item, i (item.key)}
      <div class={item.task ? "panel-item" : `label ${item.group.tone}`} class:first={i === 0} animate:flip={{ duration: 240 }} in:fade={{ duration: 240 }} out:fade={{ duration: 160 }}>
        {#if item.task}<TaskRow task={item.task} />{:else}{item.group.name}<i>{item.group.tasks.length}</i>{/if}
      </div>
    {:else}
      <div class="panel-empty">비어 있는 날</div>
    {/each}
  {/key}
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
  /* 맨 위 이름. :first-child 로 두면 지워져 흐려지는 이름이 끝날 때까지 맨 앞을 차지해서, 다음 이름이 사라진 뒤에야 위로 튄다 */
  .label.first {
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
