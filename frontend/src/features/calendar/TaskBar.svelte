<!--
  달력의 한 주 안에 그리는 막대 하나. 누르면 상세가 열리고, 끌면 날짜가 옮겨지고, 양 끝을 끌면 기간이 바뀐다.
  업무 막대는 맨 앞에 상태 동그라미(목록 줄과 같은 StatusIcon)를, 일정 막대는 같은 크기의 일정 아이콘을 둔다. 그래서 제목이 같은 자리에서 시작한다.
  오른쪽 단추로 누르면 메뉴(상태 · 복제 · 삭제)가 뜬다.
  상태는 맨 앞 동그라미로만 보인다 (완료는 취소선도 긋는다). 테두리는 고른 막대에만 그린다.
  상태를 바꾸는 것은 오른쪽 단추 메뉴, 오른쪽 칸, 상세에서 한다.
  반복 날짜(planned, 원본을 펼친 건)도 평범한 막대처럼 그린다. 열거나 끌거나 메뉴를 띄우면 그 날짜의 예외 건이 된다 (actions.realize).
  반복 날짜는 끝을 끌어 기간을 바꾸지 못한다 (바꾸려면 열어서 그 날의 날짜를 고친다).
  반복 날짜는 원본과 id 가 같아서, 마우스를 올리면 같은 반복의 펼친 막대가 함께 진해진다 (주를 넘긴 막대도 같다).
-->
<script lang="ts" module>
  // 마우스가 올라가 있는 업무의 id. 모든 막대가 함께 본다.
  const hover = $state<{ id: number | null }>({ id: null });
</script>

<script lang="ts">
  import { Status, type Task } from "$lib/api";
  import { addDays, diffDays, type ISODate } from "$lib/core/dates";
  import { isPlanned } from "$lib/core/repeat";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import { isEvent, lateDays, STATUS_LABEL } from "$lib/core/tasks";
  import { clock } from "$lib/state/clock.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import ImportantMark from "$lib/ui/ImportantMark.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";
  import type { Piece } from "./weekModel";

  interface Props {
    piece: Piece<Task>;
    /** 이 막대가 놓인 주의 첫날 */
    ws: ISODate;
  }
  let { piece, ws }: Props = $props();

  const task = $derived(piece.item);
  const planned = $derived(isPlanned(task));
  const isDone = $derived(task.status === Status.StatusDone);
  const hue = $derived(data.hueOf(task));
  const showFlag = $derived(!isDone && task.important);
  // 가리킴 · 선택은 따로 계산해 두어, 마우스가 옮겨 갈 때 모든 막대가 아니라 바뀐 막대만 다시 그려지게 한다.
  const hovered = $derived(hover.id === task.id);
  const selected = $derived(ui.taskId === task.id);
  /** 기한이 지난 날 수. 마감일이 든 주의 막대 끝에 「N일 지남」으로 적고, 그때는 마감 시각 대신 적는다 */
  const late = $derived(piece.endsHere ? lateDays(task, clock.today) : 0);
  // 여러 날 업무는 끝나는 막대의 오른쪽 끝에 마감 시각을 적는다 (하루짜리는 막대가 짧아 시작 시각만).
  const showDueTime = $derived(!late && piece.endsHere && task.dueTime !== "" && task.start !== task.due);

  const open = () => actions.open(task);

  function openMenu(e: MouseEvent) {
    e.preventDefault();
    actions.openMenu(task, e.clientX, e.clientY);
  }

  function ondragstart(e: DragEvent) {
    // 끝을 잡고 기간을 조절하는 중이면 옮기기는 시작하지 않는다.
    if (drag.resizing || !e.dataTransfer || !(e.currentTarget instanceof HTMLElement)) return e.preventDefault();
    // 막대의 어느 칸을 잡았는지 기억해 두었다가, 놓은 날짜에 그 칸이 오도록 옮긴다.
    const box = e.currentTarget.getBoundingClientRect();
    const cell = Math.max(0, Math.min(piece.len - 1, Math.floor((e.clientX - box.left) / (box.width / piece.len))));
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", String(task.id));
    drag.startMove(task, diffDays(task.start, addDays(ws, piece.col + cell)));
  }

  function startResize(e: PointerEvent, edge: "start" | "due") {
    if (e.button !== 0) return; // 왼쪽 단추로 누른 것만
    e.preventDefault();
    e.stopPropagation();
    drag.resizing = { id: task.id, edge, start: task.start, due: task.due };
  }
</script>

<div
  class="bar"
  class:hue-soft={hue !== undefined}
  class:task-plain={hue === undefined}
  class:task-done={isDone}
  class:selected
  class:hovered
  class:flat-left={piece.flatLeft}
  class:flat-right={piece.flatRight}
  style:grid-column="{piece.col + 1} / span {piece.len}"
  style:grid-row={piece.lane + 1}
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
  onpointerenter={() => (hover.id = task.id)}
  onpointerleave={() => hover.id === task.id && (hover.id = null)}
>
  <!-- 끝을 잡는 손잡이는 마우스 전용이다. 키보드로는 상세의 날짜 칸에서 기간을 바꾼다 -->
  {#if piece.startsHere && !planned}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <i class="grip left" onpointerdown={(e) => startResize(e, "start")}></i>
  {/if}
  <!-- 맨 앞 아이콘: 업무는 상태 동그라미, 일정은 일정 아이콘 -->
  {#if isEvent(task)}
    <span class="lead event" title="일정"><Icon name="event" size={16} /></span>
  {:else}
    <span class="lead" title={STATUS_LABEL[task.status]}><StatusIcon status={task.status} size={14} /></span>
  {/if}
  <span class="title">
    <!-- 제목은 주마다 다시 적지만, 시작 시각은 시작일이 든 주에만 적는다 -->
    {#if piece.startsHere && task.time}<span class="time">{task.time}</span>{/if}{task.title}
  </span>
  {#if showFlag}<span class="flag" title="중요"><ImportantMark /></span>{/if}
  {#if showDueTime}<span class="due-time" title="마감 시각">~{task.dueTime}</span>{/if}
  {#if late}<span class="late" title="기한 지남">{late}일 지남</span>{/if}
  {#if piece.endsHere && !planned}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <i class="grip right" onpointerdown={(e) => startResize(e, "due")}></i>
  {/if}
</div>

<style>
  .bar {
    position: relative;
    display: flex;
    align-items: center;
    gap: 4px;
    min-width: 0;
    margin: 0 5px;
    padding: 0 10px 0 2px;
    border-radius: var(--r-sm);
    font-size: 13px;
    font-weight: 500;
    line-height: var(--bar-h);
    white-space: nowrap;
    overflow: hidden;
    cursor: grab;
    /* 그림자(--task-shadow)는 모든 막대에 같게 그리고, 고른 막대에만 선택 테두리를 더한다 */
    box-shadow: var(--task-shadow);
  }
  .bar:hover,
  .bar.hovered {
    filter: brightness(0.965);
  }
  .bar:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }
  .selected {
    box-shadow:
      0 0 0 2px var(--ac),
      var(--task-shadow);
  }
  /* 글자가 막대 가장자리에 붙지 않게 띄운다 */
  .title {
    flex: 1;
    min-width: 0;
    padding-left: 8px;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* 상태 동그라미 자리 */
  .lead {
    display: grid;
    flex: none;
    margin-left: 7px;
  }
  /*
    일정 아이콘은 그림 안 여백 때문에 14px 로 그리면 꽉 찬 상태 동그라미(14px)보다 작아 보여서 16px 로 그린다 (16px 이면 가운데도 맞는다).
    넓어진 2px 는 양옆 여백에서 1px 씩 빼서 제목이 업무 막대와 같은 자리에서 시작하게 한다.
  */
  .lead.event {
    margin: 0 -1px 0 6px;
    opacity: 0.7;
  }
  .lead + .title {
    padding-left: 2px;
  }
  .time {
    margin-right: 5px;
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
    opacity: 0.65;
  }
  .flag {
    display: grid;
  }
  /* 시작 시각(.time)과 같은 흐린 글자 */
  .due-time {
    flex: none;
    margin-left: 2px;
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
    opacity: 0.65;
  }

  .late {
    flex: none;
    margin-left: 4px;
    font-size: 11.5px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    color: var(--red);
  }

  /* 양 끝의 손잡이: 좌우로 끌어 기간을 조절한다 */
  .grip {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 1;
    width: 9px;
    cursor: ew-resize;
  }
  .grip.left {
    left: 0;
  }
  .grip.right {
    right: 0;
  }
  .grip:hover {
    background: rgb(0 0 0 / 0.14);
  }

  /* 주를 넘어 바로 이어지는 쪽은 모서리를 붙인다 */
  .flat-left {
    margin-left: 0;
    border-top-left-radius: 0;
    border-bottom-left-radius: 0;
  }
  .flat-right {
    margin-right: 0;
    border-top-right-radius: 0;
    border-bottom-right-radius: 0;
  }

  .task-done .title {
    text-decoration: line-through;
  }
</style>
