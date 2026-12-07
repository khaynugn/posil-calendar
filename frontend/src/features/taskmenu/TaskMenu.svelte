<!--
  업무를 마우스 오른쪽 단추로 눌렀을 때 뜨는 메뉴: 상태 바꾸기(업무만), 분류 바꾸기(업무 ↔ 일정), 복제, 삭제.
  반복 날짜의 삭제는 누르면 그 자리에 「이 날만 · 이 날부터 · 모든 반복」이 펼쳐지고, 고르면 바로 지운다.
  달력 막대와 오른쪽 칸의 목록 줄이 ui.openMenu 로 연다. 본 창은 열 때마다 이 부품을 새로 만든다 (MainWindow).
  바깥을 누르거나, Esc 를 누르거나, 휠을 굴리거나, 창이 바뀌면 닫힌다.
-->
<script lang="ts">
  import { Kind, Status, type DeleteScope, type Task } from "$lib/api";
  import { isEvent, STATUS_LABEL } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { ui, type TaskMenuAt } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";

  interface Props {
    /** 어느 업무의 메뉴를 어디에 띄울지 */
    menu: TaskMenuAt;
  }
  let { menu }: Props = $props();

  const STATUSES = [Status.StatusTodo, Status.StatusDoing, Status.StatusHold, Status.StatusDone];
  /** 메뉴와 창 가장자리 사이에 남기는 틈(px) */
  const EDGE = 8;
  /** 확인 글로 바뀐 직후의 클릭은 무시한다. 무심코 두 번 누른 것이 곧바로 삭제되지 않게 한다 (ConfirmButton 과 같은 값). */
  const SETTLE_MS = 400;

  // 메뉴가 떠 있는 동안 다른 창에서 지워졌으면 아무것도 그리지 않는다.
  const task = $derived(data.tasks.find((t) => t.id === menu.taskId));
  let root: HTMLDivElement | undefined = $state();
  /** 삭제를 한 번 누른 시각. 0 이면 아직 누르지 않았다 */
  let armedAt = $state(0);
  /** 반복 날짜의 삭제 범위를 펼쳤는지 */
  let scoping = $state(false);
  const SCOPES: { scope: DeleteScope; label: string }[] = [
    { scope: "one", label: "이 날만 삭제" },
    { scope: "following", label: "이 날부터 삭제" },
    { scope: "all", label: "모든 반복 삭제" },
  ];

  /** 누른 자리에 놓되 창 밖으로 나가지 않게 당기고, 키보드가 메뉴에서 시작되게 커서를 둔다. */
  function place(node: HTMLElement) {
    const box = node.getBoundingClientRect();
    node.style.left = `${Math.max(EDGE, Math.min(menu.x, window.innerWidth - box.width - EDGE))}px`;
    node.style.top = `${Math.max(EDGE, Math.min(menu.y, window.innerHeight - box.height - EDGE))}px`;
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

  /** 삭제는 되돌릴 수 없으므로 한 번 더 눌러야 지운다. */
  function remove(target: Task, scope?: DeleteScope) {
    if (scope) {
      ui.closeMenu();
      actions.remove(target, scope);
      return;
    }
    if (target.seriesId) {
      scoping = true;
      return;
    }
    if (!armedAt) {
      armedAt = performance.now();
      return;
    }
    if (performance.now() - armedAt < SETTLE_MS) return;
    ui.closeMenu();
    actions.remove(target);
  }

  function onpointerdown(e: PointerEvent) {
    if (!(e.target instanceof Node) || !root?.contains(e.target)) ui.closeMenu();
  }

  /** Esc 는 메뉴만 닫는다. 창의 다른 Esc 처리(상세 닫기 등)보다 먼저 받는다. */
  function onkeydown(e: KeyboardEvent) {
    if (e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    ui.closeMenu();
  }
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
    {#if scoping}
      {#each SCOPES as s (s.scope)}
        <button type="button" role="menuitem" class="danger" onclick={() => remove(task, s.scope)}>
          <Icon name="trash" size={16} />
          <span>{s.label}</span>
        </button>
      {/each}
    {:else}
      <button type="button" role="menuitem" class="danger" onclick={() => remove(task)}>
        <Icon name="trash" size={16} />
        <span>{armedAt ? "한 번 더 눌러 삭제" : "삭제"}</span>
      </button>
    {/if}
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
