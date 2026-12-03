<!--
  달력 막대의 한 덩어리. 누르면 상세가 열리고, 끌면 날짜가 옮겨지고, 양 끝을 끌면 기간이 바뀐다.
  오른쪽 단추로 누르면 메뉴(상태 · 복제 · 삭제)가 뜬다.
  칸이 좁아 제목이 잘리므로 막대에는 상태 아이콘을 두지 않고 테두리로 표시한다:
  대기는 테두리 없음, 진행 중은 가는 실선, 보류는 점선, 완료는 테두리 없이 흐리게 + 취소선.
  테두리 색은 따로 정하지 않고 막대 바탕(칩 색)과 같은 색상에서 더 진하게 뽑는다.
  상태를 바꾸는 것은 오른쪽 단추 메뉴, 오른쪽 칸, 상세에서 한다.
  반복의 예정 건(아직 저장되지 않은 앞으로 올 건)은 흐리게 그리고, 누르면 그 반복의 지금 건을 연다.
  예정 건은 지금 건과 id 가 같아서, 어느 건을 골라도 같은 반복의 모든 건에 선택 표시가 함께 보인다.
  예정 건은 옮기거나 기간을 바꾸거나 메뉴를 띄울 수 없다 (바꾸려면 지금 건을 바꾼다).
-->
<script lang="ts">
  import { Kind, Priority, Status, type Task } from "$lib/api";
  import { addDays, diffDays, type ISODate } from "$lib/core/dates";
  import { isPlanned } from "$lib/core/repeat";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import type { Piece } from "./weekModel";

  interface Props {
    piece: Piece<Task>;
    /** 이 막대가 놓인 주의 첫날 */
    ws: ISODate;
  }
  let { piece, ws }: Props = $props();

  const task = $derived(piece.item);
  // 예정 건은 지금 건을 복사한 것이라 상태도 따라오지만, 실제로 생길 때는 대기로 시작하므로 상태를 그리지 않는다.
  const planned = $derived(isPlanned(task));
  const isEvent = $derived(task.kind === Kind.KindEvent);
  const isDone = $derived(!isEvent && !planned && task.status === Status.StatusDone);
  const isDoing = $derived(!isEvent && !planned && task.status === Status.StatusDoing);
  const isHold = $derived(!isEvent && !planned && task.status === Status.StatusHold);
  const multiDay = $derived(task.start !== task.due);
  const hue = $derived(data.hueOf(task));
  const showFlag = $derived(piece.lead && !planned && !isEvent && !isDone && task.priority === Priority.PriorityHigh);

  function open() {
    ui.openTask(task.id);
  }

  function openMenu(e: MouseEvent) {
    e.preventDefault();
    if (planned) return;
    ui.openMenu(task.id, e.clientX, e.clientY);
  }

  function ondragstart(e: DragEvent) {
    // 끝을 잡고 기간을 조절하는 중이면 옮기기는 시작하지 않는다.
    if (planned || drag.resizing || !e.dataTransfer || !(e.currentTarget instanceof HTMLElement)) return e.preventDefault();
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
  class:hue-soft={hue !== undefined && !isEvent && !isDone}
  class:plain={hue === undefined}
  class:event={isEvent}
  class:outlined={isEvent && multiDay}
  class:done={isDone}
  class:doing={isDoing}
  class:hold={isHold}
  class:planned
  class:selected={ui.taskId === task.id}
  class:flat-left={piece.flatLeft}
  class:flat-right={piece.flatRight}
  style:grid-column="{piece.col + 1} / span {piece.len}"
  style:grid-row={piece.lane + 1}
  style:--h={hue}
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
  <!-- 끝을 잡는 손잡이는 마우스 전용이다. 키보드로는 상세의 날짜 칸에서 기간을 바꾼다 -->
  {#if piece.startsHere && !planned}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <i class="grip left" onpointerdown={(e) => startResize(e, "start")}></i>
  {/if}
  {#if piece.startsHere && isEvent && !multiDay}<i class="dot" class:hue-dot={hue !== undefined}></i>{/if}
  <span class="title">
    {#if piece.lead}
      {#if isEvent && task.time && piece.startsHere}<span class="time">{task.time}</span>{/if}{task.title}
    {/if}
  </span>
  {#if showFlag}<span class="flag" title="우선순위 높음"><Icon name="flag" size={13} /></span>{/if}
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
    /* 상태 테두리 색: 바탕(밝기 0.93 · 채도 0.05)과 같은 색상으로 밝기 0.72 · 채도 0.13 */
    --state-color: oklch(0.72 0.13 var(--h, 285));
    /* 고른 막대는 선택 표시만 그린다. 상태 테두리와 함께 그리면 테두리가 두 줄로 보인다 */
    box-shadow: var(--pick-ring, var(--state-ring, none));
  }
  .bar:hover {
    filter: brightness(0.965);
  }
  .bar:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }
  .plain {
    background: var(--plain-bar);
    color: var(--plain-tx);
    --state-color: var(--plain-state);
  }
  /* 진행 중: 실선. 선택 표시(바깥 2px)와 헷갈리지 않게 안쪽으로 더 얇게 그린다 */
  .doing {
    --state-ring: inset 0 0 0 1.5px var(--state-color);
  }
  /* 보류: 점선 테두리. box-shadow 로는 점선을 못 그려서 안쪽으로 당긴 outline 을 쓴다 */
  .hold:not(.selected) {
    outline: 1.5px dashed var(--state-color);
    outline-offset: -1.5px;
  }
  .selected {
    --pick-ring: 0 0 0 2px var(--ac);
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* 앞에 점이 없는 덩어리는 글자가 가장자리에 붙지 않게 띄운다 */
  .title:first-child,
  .grip + .title {
    padding-left: 8px;
  }
  .time {
    margin-right: 6px;
    font-weight: 400;
    opacity: 0.65;
  }
  .flag {
    display: grid;
    color: var(--red);
  }
  .dot {
    flex: none;
    width: 10px;
    height: 10px;
    margin: 0 3px 0 7px;
    border-radius: 50%;
  }
  /* 칩이 없으면 기본 색 점. 칩이 있으면 전역 .hue-dot 이 칩 색을 칠한다 */
  .dot:not(.hue-dot) {
    background: var(--plain-dot);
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

  /* 일정: 하루짜리는 점 + 글자만, 여러 날은 테두리만 */
  .event {
    background: none;
    color: var(--tx);
  }
  .event:hover {
    background: var(--fill);
    filter: none;
  }
  .outlined {
    --state-ring: inset 0 0 0 1.5px oklch(0.87 0.07 var(--h, 285));
  }
  .outlined.plain {
    --state-ring: inset 0 0 0 1.5px var(--plain-line);
  }

  .done {
    background: oklch(0.968 0.018 var(--h, 285));
    color: oklch(0.64 0.04 var(--h, 285));
  }
  .done.plain {
    background: var(--fill);
    color: var(--tx-3);
  }
  .done .title {
    text-decoration: line-through;
  }

  /* 반복의 예정 건: 상태 테두리 없이 흐리게. 끌 수 없으므로 손 모양 대신 누르는 모양 */
  .planned {
    opacity: 0.45;
    cursor: pointer;
  }
  /* 고른 반복의 예정 건은 선택 테두리가 흐려지지 않게 덜 흐리게 한다 (지금 건보다는 흐리게) */
  .planned.selected {
    opacity: 0.75;
  }
</style>
