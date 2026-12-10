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
    <StatusButton status={task.status} size={16} onclick={() => actions.cycleStatus(task)} />
  {/if}
  {#if showFlag}<span class="flag" title="중요"><ImportantMark /></span>{/if}
  <span class="title">{#if task.time}<span class="time">{task.time}</span>{/if}{task.title}</span>
  {#if note.text}<span class="note" class:late={note.late}>{note.text}</span>{/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 36px;
    /* 줄마다 바탕이 있어서 서로 붙지 않게 띄운다 */
    margin-block: 4px;
    padding: 0 9px 0 7px;
    border-radius: 10px;
    /* 달력 막대와 같은 그림자. 칩이 있든 없든 같다 */
    box-shadow: var(--task-shadow);
    font-size: 14px;
    cursor: pointer;
  }
  .row:hover {
    filter: brightness(0.965);
  }
  .row:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: -2px;
  }
  /* 일정 아이콘. 업무의 상태 단추(16px 동그라미 + 여백 = 24px)와 같은 자리를 차지한다 */
  .lead {
    flex: none;
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    opacity: 0.8;
  }
  .title {
    flex: 1;
    min-width: 0;
    /* 정수 줄 높이라야 36px 줄 안에서 글자가 위아래 가운데에 온다 */
    line-height: 20px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .time {
    margin-right: 7px;
    font-size: 12.5px;
    font-variant-numeric: tabular-nums;
    opacity: 0.55;
  }
  /* 완료는 바탕색은 그대로 두고 제목만 옅게 긋는다 */
  .task-done .title {
    opacity: 0.5;
    text-decoration: line-through;
    text-decoration-thickness: 1px;
  }
  /* 시각은 제목 안에 있어 투명도가 곱해지므로 완료 줄에서는 제목의 옅기만 따른다 */
  .task-done .time {
    opacity: 1;
  }
  /* 상태 단추 상자(24px)의 안쪽 여백 4px 만큼 당겨, 동그라미 · 중요 표시 · 제목 사이를 모두 8px 로 맞춘다 */
  .flag {
    flex: none;
    display: grid;
    margin-left: -4px;
  }
  /* 오른쪽 글(~12/12 · 체크 수 · N일 지남)은 작은 알약. 바탕은 줄 색 위에 반투명 흰색, 기한 지남만 옅은 빨강 */
  .note {
    flex: none;
    display: inline-grid;
    place-items: center;
    /* 높이 · 줄 높이 20px: 숫자가 위아래 가운데에 온다 (「일 지남」의 한글은 숫자보다 키가 커서 0.5px 위) */
    height: 20px;
    line-height: 20px;
    padding: 0 8px;
    border-radius: 10px;
    background: var(--glass);
    font-size: 12px;
    font-weight: 600;
    color: color-mix(in srgb, currentColor 75%, transparent);
    white-space: nowrap;
  }
  .note.late {
    background: var(--red-soft);
    color: var(--red-tx);
  }
</style>
