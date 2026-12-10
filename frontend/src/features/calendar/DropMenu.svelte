<!--
  달력에 업무를 끌어 놓았을 때 놓은 자리에 뜨는 작은 메뉴: 이동, 복사.
  고르는 동안 놓은 날짜 칸은 칠해 둔다 (drag.preview). Enter 를 누르면 이동한다.
  바깥을 누르거나, Esc 를 누르거나, 휠을 굴리거나, 창 크기가 바뀌면 아무것도 하지 않고 닫힌다.
  창이 포커스를 잃어도 닫지 않는다. 답을 기다리는 질문이라 다른 창에 다녀와도 남고, 놓는 순간 Windows 끌기가 포커스를 건드려도 닫히지 않는다.
  모양과 놓는 자리는 업무 오른쪽 단추 메뉴(TaskMenu)와 같다. 본 창(MainWindow)이 놓을 때마다 새로 만든다.
-->
<script lang="ts">
  import type { Task } from "$lib/api";
  import type { DateRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { drag, type Dropped } from "$lib/state/drag.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import { escapeCloses } from "$lib/ui/escape";

  interface Props {
    dropped: Dropped;
  }
  let { dropped }: Props = $props();

  /** 메뉴와 창 가장자리 사이에 남기는 틈(px) */
  const EDGE = 8;
  let root: HTMLDivElement | undefined = $state();

  /** 놓은 자리에 두되 창 밖으로 나가지 않게 당기고, Enter 로 바로 옮길 수 있게 「이동」에 커서를 둔다. */
  function place(node: HTMLElement) {
    // 나타나는 움직임(float-in)이 처음에 0.96배로 줄여 그리므로, 화면에 그려진 크기 대신 본래 크기(offset)로 잰다
    node.style.left = `${Math.max(EDGE, Math.min(dropped.x, window.innerWidth - node.offsetWidth - EDGE))}px`;
    node.style.top = `${Math.max(EDGE, Math.min(dropped.y, window.innerHeight - node.offsetHeight - EDGE))}px`;
    node.querySelector("button")?.focus();
  }

  const close = () => (drag.dropped = null);

  /** 닫은 뒤에 한다. dropped 는 drag.dropped 를 그대로 읽는 prop 이라 닫으면 null 이 되므로 업무와 기간을 먼저 꺼내 둔다 */
  function choose(run: (task: Task, range: DateRange) => Promise<unknown>) {
    const { task, range } = dropped;
    close();
    run(task, range);
  }

  function onpointerdown(e: PointerEvent) {
    if (!(e.target instanceof Node) || !root?.contains(e.target)) close();
  }

  const onkeydown = escapeCloses(() => true, close);
</script>

<svelte:window onpointerdowncapture={onpointerdown} onkeydowncapture={onkeydown} onwheel={close} onresize={close} />

<!-- data-keep-selection: 메뉴를 누르는 것은 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
<div class="menu" role="menu" aria-label="끌어 놓은 업무" tabindex="-1" data-keep-selection bind:this={root} use:place>
  <button type="button" role="menuitem" onclick={() => choose(actions.moveTo)}>
    <Icon name="calendar" size={16} />
    <span>이동</span>
  </button>
  <button type="button" role="menuitem" onclick={() => choose(actions.copyTo)}>
    <Icon name="copy" size={16} />
    <span>복사</span>
  </button>
</div>

<style>
  .menu {
    position: fixed;
    z-index: 40;
    display: flex;
    flex-direction: column;
    min-width: 112px;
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
  button > :global(svg) {
    flex: none;
    color: var(--tx-2);
  }
</style>
