<!--
  오른쪽 칸 목록의 한 줄. 누르면 상세가 열리고, 달력으로 끌어다 놓으면 그 날짜로 옮겨진다. 오른쪽 단추로 누르면 메뉴가 뜬다.
  반복의 예정 건은 흐리게, 상태 단추 자리에 반복 아이콘을 두고, 누르면 그 반복의 지금 건을 연다 (끌기 · 메뉴 없음).
-->
<script lang="ts">
  import { Kind, Priority, Status, type Task } from "$lib/api";
  import { md } from "$lib/core/dates";
  import { isPlanned } from "$lib/core/repeat";
  import { rowNote } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import StatusButton from "$lib/ui/StatusButton.svelte";

  interface Props {
    task: Task;
  }
  let { task }: Props = $props();

  const planned = $derived(isPlanned(task));
  const isEvent = $derived(task.kind === Kind.KindEvent);
  const isDone = $derived(!isEvent && !planned && task.status === Status.StatusDone);
  const hue = $derived(data.hueOf(task));
  // 예정 건의 체크리스트 진행은 지금 건의 것이라 적지 않는다. 일정은 시각, 여러 날 업무는 끝나는 날만 적는다.
  const note = $derived(
    planned
      ? { text: isEvent ? task.time : task.start !== task.due ? `~${md(task.due)}` : "", late: false }
      : rowNote(task, clock.today),
  );
  const showFlag = $derived(!planned && !isEvent && !isDone && task.priority === Priority.PriorityHigh);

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
  class:done={isDone}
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
  {:else if isEvent}
    <span class="lead"><i class="dot" class:hue-dot={hue !== undefined} style:--h={hue}></i></span>
  {:else}
    <StatusButton status={task.status} onclick={() => actions.cycleStatus(task)} />
  {/if}
  <span class="title">{task.title}</span>
  {#if showFlag}<span class="flag" title="우선순위 높음"><Icon name="flag" size={14} /></span>{/if}
  {#if note.text}<span class="note" class:late={note.late}>{note.text}</span>{/if}
  {#if !isEvent && hue !== undefined}<i class="dot hue-dot" style:--h={hue}></i>{/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 46px;
    padding: 0 14px 0 8px;
    border-radius: var(--r-md);
    font-size: 14.5px;
    cursor: pointer;
  }
  .row:hover {
    background: var(--fill);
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
  .done .title {
    text-decoration: line-through;
    color: var(--tx-3);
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
    color: var(--tx-3);
    white-space: nowrap;
  }
  .note.late {
    color: var(--red);
    font-weight: 600;
  }
  .dot {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }
  /* 칩이 없으면 기본 색 점. 칩이 있으면 전역 .hue-dot 이 칩 색을 칠한다 */
  .dot:not(.hue-dot) {
    background: var(--plain-dot);
  }
</style>
