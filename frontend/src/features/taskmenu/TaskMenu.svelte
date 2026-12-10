<!--
  업무를 마우스 오른쪽 단추로 눌렀을 때 뜨는 메뉴: 상태 바꾸기(업무만), 분류 바꾸기(업무 ↔ 일정), 복제, 삭제.
  삭제는 메뉴를 닫고 삭제 확인 팝업을 띄운다 (deleteAsk).
  달력 막대와 오른쪽 칸의 목록 줄이 ui.openMenu 로 연다. 본 창은 열 때마다 이 부품을 새로 만든다 (MainWindow).
  바깥을 누르거나, Esc 를 누르거나, 휠을 굴리거나, 창이 바뀌면 닫힌다.
-->
<script lang="ts">
  import { Kind, Status, type Task } from "$lib/api";
  import { isEvent, STATUS_LABEL } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { deleteAsk } from "$lib/state/deleteAsk.svelte";
  import { ui, type TaskMenuAt } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";
  import { escapeCloses } from "$lib/ui/escape";

  interface Props {
    /** 어느 업무의 메뉴를 어디에 띄울지 */
    menu: TaskMenuAt;
  }
  let { menu }: Props = $props();

  const STATUSES = [Status.StatusTodo, Status.StatusDoing, Status.StatusHold, Status.StatusDone];
  /** 메뉴와 창 가장자리 사이에 남기는 틈(px) */
  const EDGE = 8;

  // 메뉴가 떠 있는 동안 다른 창에서 지워졌으면 아무것도 그리지 않는다.
  const task = $derived(data.tasks.find((t) => t.id === menu.taskId));
  let root: HTMLDivElement | undefined = $state();

  /** 누른 자리에 놓되 창 밖으로 나가지 않게 당기고, 키보드가 메뉴에서 시작되게 커서를 둔다. */
  function place(node: HTMLElement) {
    // 나타나는 움직임(float-in)이 처음에 0.96배로 줄여 그리므로, 화면에 그려진 크기 대신 본래 크기(offset)로 잰다
    node.style.left = `${Math.max(EDGE, Math.min(menu.x, window.innerWidth - node.offsetWidth - EDGE))}px`;
    node.style.top = `${Math.max(EDGE, Math.min(menu.y, window.innerHeight - node.offsetHeight - EDGE))}px`;
    node.focus();
  }

  function setStatus(target: Task, status: Status) {
    ui.closeMenu();
    if (target.status !== status) actions.update(target.id, { status });
  }

  function setKind(target: Task, kind: Kind) {
    ui.closeMenu();
    actions.setKind(target, kind);
  }

  function duplicate(target: Task) {
    ui.closeMenu();
    actions.duplicate(target);
  }

  function remove(target: Task) {
    ui.closeMenu();
    deleteAsk.task(target);
  }

  function onpointerdown(e: PointerEvent) {
    if (!(e.target instanceof Node) || !root?.contains(e.target)) ui.closeMenu();
  }

  const onkeydown = escapeCloses(
    () => true,
    () => ui.closeMenu(),
  );
</script>

<svelte:window
  onpointerdowncapture={onpointerdown}
  onkeydowncapture={onkeydown}
  onwheel={() => ui.closeMenu()}
  onresize={() => ui.closeMenu()}
  onblur={() => ui.closeMenu()}
/>

{#if task}
  <!-- data-keep-selection: 메뉴를 누르는 것은 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
  <div class="menu" role="menu" aria-label={task.title} tabindex="-1" data-keep-selection bind:this={root} use:place>
    {#if isEvent(task)}
      <button type="button" role="menuitem" onclick={() => setKind(task, Kind.KindTask)}>
        <Icon name="task" size={16} />
        <span>업무로 바꾸기</span>
      </button>
    {:else}
      {#each STATUSES as status (status)}
        {@const current = task.status === status}
        <button type="button" role="menuitemradio" aria-checked={current} onclick={() => setStatus(task, status)}>
          <StatusIcon {status} size={16} />
          <span>{STATUS_LABEL[status]}</span>
          {#if current}<Icon name="check" size={14} />{/if}
        </button>
      {/each}
      <hr />
      <button type="button" role="menuitem" title="끝낼 필요가 없는 일정 (기한 지남에 뜨지 않음)" onclick={() => setKind(task, Kind.KindEvent)}>
        <Icon name="event" size={16} />
        <span>일정으로 바꾸기</span>
      </button>
    {/if}
    <hr />
    <button type="button" role="menuitem" onclick={() => duplicate(task)}>
      <Icon name="copy" size={16} />
      <span>복제</span>
    </button>
    <button type="button" role="menuitem" class="danger" onclick={() => remove(task)}>
      <Icon name="trash" size={16} />
      <span>삭제</span>
    </button>
  </div>
{/if}

<style>
  .menu {
    position: fixed;
    z-index: 40;
    display: flex;
    flex-direction: column;
    min-width: 172px;
    padding: 5px;
    border-radius: var(--r-md);
    background: var(--surface);
    box-shadow: var(--shadow-pop);
    outline: 0;
    animation: float-in 0.24s cubic-bezier(0.2, 0.9, 0.3, 1) both;
  }
  button {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 34px;
    padding: 0 10px;
    border-radius: var(--r-sm);
    font-size: 13.5px;
    color: var(--tx);
    white-space: nowrap;
  }
  button:hover,
  button:focus-visible {
    background: var(--fill);
    outline: 0;
  }
  /* 글자가 남는 자리를 차지해서, 지금 상태의 체크 표시가 오른쪽 끝에 놓인다 */
  button span {
    flex: 1;
    text-align: left;
  }
  button > :global(svg) {
    flex: none;
    color: var(--tx-2);
  }
  .danger,
  .danger > :global(svg) {
    color: var(--red);
  }
  hr {
    margin: 4px 6px;
    border: 0;
    border-top: 1px solid var(--line);
  }
</style>
