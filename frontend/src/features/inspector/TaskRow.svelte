<!--
  오른쪽 칸 목록의 한 줄. 누르면 상세가 열리고, 달력으로 끌어다 놓으면 그 날짜로 옮겨진다. 오른쪽 단추로 누르면 메뉴가 뜬다.
  반복 날짜도 평범한 줄과 같다. 열거나 끌거나 메뉴를 띄우면 그 날짜의 예외 건이 된다 (actions.realize).
  일정은 끝낼 것이 없어서 상태 단추 자리에 달력 아이콘을 둔다.
-->
<script lang="ts">
  import { Status, type Task } from "$lib/api";
  import { isEvent, rowNote } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import ImportantMark from "$lib/ui/ImportantMark.svelte";
  import StatusButton from "$lib/ui/StatusButton.svelte";

  interface Props {
    task: Task;
  }
  let { task }: Props = $props();

  const isDone = $derived(task.status === Status.StatusDone);
  // 달력 막대와 같은 바탕색: 칩 색, 칩이 없으면 plain, 완료는 흐리게
  const hue = $derived(data.hueOf(task));
  const note = $derived(rowNote(task, clock.today));
  const showFlag = $derived(!isDone && task.important);

  // 반복 날짜(planned)는 열거나 메뉴를 띄울 때 그 날짜의 예외 건으로 바뀐다 (actions.realize).
  const open = () => actions.open(task);

  function openMenu(e: MouseEvent) {
    e.preventDefault();
    actions.openMenu(task, e.clientX, e.clientY);
  }

  function ondragstart(e: DragEvent) {
    if (!e.dataTransfer) return e.preventDefault();
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", String(task.id));
    // 목록의 줄은 시작일을 잡은 것으로 본다: 놓은 날짜가 새 시작일이 된다.
    drag.startMove(task, 0);
  }
</script>

<div
  class="row"
  class:hue-soft={hue !== undefined}
  class:task-plain={hue === undefined}
  class:task-done={isDone}
  style:--h={hue}
  title={task.title}
  role="button"
  tabindex="0"
  draggable="true"
  onclick={open}
  oncontextmenu={openMenu}
  onkeydown={(e) => e.key === "Enter" && e.target === e.currentTarget && open()}
  {ondragstart}
  ondragend={() => drag.endMove()}
>
  {#if isEvent(task)}
    <span class="lead"><Icon name="event" size={16} /></span>
  {:else}
    <StatusButton status={task.status} onclick={() => actions.cycleStatus(task)} />
  {/if}
  <span class="title">{#if task.time}<span class="time">{task.time}</span>{/if}{task.title}</span>
  {#if showFlag}<span class="flag" title="중요"><ImportantMark /></span>{/if}
  {#if note.text}<span class="note" class:late={note.late}>{note.text}</span>{/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: 10px;
    /* 달력 막대(24px)와 같은 비율로 맞춘 높이 */
    height: 42px;
    /* 줄마다 바탕이 있어서 서로 붙지 않게 띄운다 */
    margin-block: 4px;
    padding: 0 14px 0 8px;
    border-radius: var(--r-md);
    /* 달력 막대와 같은 그림자. 칩이 있든 없든 같다 */
    box-shadow: var(--task-shadow);
    font-size: 14.5px;
    cursor: pointer;
  }
  .row:hover {
    filter: brightness(0.965);
  }
  .row:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: -2px;
  }
  .lead {
    flex: none;
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .time {
    margin-right: 7px;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
    opacity: 0.65;
  }
  .task-done .title {
    text-decoration: line-through;
  }
  .flag {
    flex: none;
    display: grid;
  }
  .note {
    flex: none;
    font-size: 13px;
    opacity: 0.7;
    white-space: nowrap;
  }
  .note.late {
    opacity: 1;
    color: var(--red);
    font-weight: 600;
  }
</style>
