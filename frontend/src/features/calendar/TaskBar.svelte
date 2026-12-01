<script lang="ts">
  import { Kind, Priority, Status, type Task } from "$lib/api";
  import { data } from "$lib/state/data.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";
  import type { Piece } from "./weekModel";

  interface Props {
    piece: Piece<Task>;
  }
  let { piece }: Props = $props();

  const task = $derived(piece.item);
  const isEvent = $derived(task.kind === Kind.KindEvent);
  const isDone = $derived(!isEvent && task.status === Status.StatusDone);
  const multiDay = $derived(task.start !== task.due);
  const hue = $derived(data.hueOf(task));
  const showFlag = $derived(piece.lead && !isEvent && !isDone && task.priority === Priority.PriorityHigh);
</script>

<div
  class="bar"
  class:hue-soft={hue !== undefined && !isEvent && !isDone}
  class:plain={hue === undefined}
  class:event={isEvent}
  class:outlined={isEvent && multiDay}
  class:done={isDone}
  class:flat-left={piece.flatLeft}
  class:flat-right={piece.flatRight}
  style:grid-column="{piece.col + 1} / span {piece.len}"
  style:grid-row={piece.lane + 1}
  style:--h={hue}
  title={task.title}
>
  {#if piece.startsHere}
    {#if isEvent}
      {#if !multiDay}<i class="dot" class:hue-dot={hue !== undefined}></i>{/if}
    {:else}
      <StatusIcon status={task.status} size={15} />
    {/if}
  {/if}
  <span class="title">
    {#if piece.lead}
      {#if isEvent && task.time && piece.startsHere}<span class="time">{task.time}</span>{/if}{task.title}
    {/if}
  </span>
  {#if showFlag}<span class="flag"><Icon name="flag" size={13} /></span>{/if}
</div>

<style>
  .bar {
    position: relative;
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
    margin: 0 5px;
    padding: 0 10px 0 6px;
    border-radius: var(--r-sm);
    font-size: 13px;
    font-weight: 500;
    line-height: var(--bar-h);
    white-space: nowrap;
    overflow: hidden;
    /* 대기 상태의 빈 동그라미는 막대 글자색을 따라간다 */
    --todo-ring: color-mix(in oklch, currentColor 50%, transparent);
  }
  .plain {
    background: oklch(0.945 0.006 285);
    color: #414856;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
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
    border-radius: 50%;
    background: #c3c8d1;
  }

  /* 주를 넘어 바로 이어지는 쪽은 모서리를 붙인다 */
  .flat-left {
    margin-left: 0;
    padding-left: 12px;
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
    padding-left: 9px;
  }
  .outlined {
    box-shadow: inset 0 0 0 1.5px oklch(0.87 0.07 var(--h, 285));
    padding-left: 11px;
  }
  .outlined.plain {
    box-shadow: inset 0 0 0 1.5px var(--fill-strong);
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
</style>
