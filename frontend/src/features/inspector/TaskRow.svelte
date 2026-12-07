<!--
  오른쪽 칸 목록의 한 줄. 누르면 상세가 열리고, 달력으로 끌어다 놓으면 그 날짜로 옮겨진다. 오른쪽 단추로 누르면 메뉴가 뜬다.
  반복의 예정 건은 흐리게, 상태 단추 자리에 반복 아이콘을 두고, 누르면 그 반복의 지금 건을 연다 (끌기 · 메뉴 없음).
  일정은 끝낼 것이 없어서 상태 단추 자리에 달력 아이콘을 둔다.
-->
<script lang="ts">
  import { Priority, Status, type Task } from "$lib/api";
  import { md } from "$lib/core/dates";
  import { isPlanned } from "$lib/core/repeat";
  import { isEvent, rowNote } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import PriorityIcon from "$lib/ui/PriorityIcon.svelte";
  import StatusButton from "$lib/ui/StatusButton.svelte";

  interface Props {
    task: Task;
  }
  let { task }: Props = $props();

  const planned = $derived(isPlanned(task));
  const isDone = $derived(!planned && task.status === Status.StatusDone);
  // 달력 막대와 같은 바탕색: 칩 색, 칩이 없으면 plain, 완료는 흐리게
  const hue = $derived(data.hueOf(task));
  // 예정 건의 체크리스트 진행은 지금 건의 것이라 적지 않는다. 여러 날 업무는 끝나는 날만 적는다.
  const note = $derived(planned ? { text: task.start !== task.due ? `~${md(task.due)}` : "", late: false } : rowNote(task, clock.today));
  const showFlag = $derived(!planned && !isDone && task.priority === Priority.PriorityHigh);

  function open() {
    ui.openTask(task.id);
  }

  function openMenu(e: MouseEvent) {
    e.preventDefault();
    if (planned) return;
    ui.openMenu(task.id, e.clientX, e.clientY);
  }

  function ondragstart(e: DragEvent) {
    if (planned || !e.dataTransfer) return e.preventDefault();
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", String(task.id));
    // 목록의 줄은 시작일을 잡은 것으로 본다: 놓은 날짜가 새 시작일이 된다.
    drag.startMove(task, 0);
  }
</script>

<div
  class="row"
  class:hue-soft={hue !== undefined && !isDone}
  class:task-plain={hue === undefined}
  class:task-done={isDone}
  style:--h={hue}
  class:planned
  title={planned ? `반복 예정: ${task.title}` : task.title}
  role="button"
  tabindex="0"
  draggable={!planned}
  onclick={open}
  oncontextmenu={openMenu}
  onkeydown={(e) => e.key === "Enter" && e.target === e.currentTarget && open()}
  {ondragstart}
  ondragend={() => drag.endMove()}
>
  {#if planned}
    <span class="lead"><Icon name="repeat" size={15} /></span>
  {:else if isEvent(task)}
    <span class="lead"><Icon name="event" size={16} /></span>
  {:else}
    <StatusButton status={task.status} onclick={() => actions.cycleStatus(task)} />
  {/if}
  <span class="title">{#if task.time}<span class="time">{task.time}</span>{/if}{task.title}</span>
  {#if showFlag}<span class="flag" title="우선순위 높음"><PriorityIcon value={task.priority} size={14} /></span>{/if}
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
  .planned {
    opacity: 0.55;
  }
  .planned .lead {
    color: var(--tx-3);
  }
  .flag {
    flex: none;
    display: grid;
    color: var(--red);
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
