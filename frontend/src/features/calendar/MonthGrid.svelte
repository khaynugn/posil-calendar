<!--
  달력. 주가 위아래로 이어지고, 휠을 굴린 만큼 부드럽게 움직인다.
  스크롤이 잠시 멈추면 가장 가까운 달의 첫 주가 맨 위에 오도록 마저 움직인다 (다음 달까지 절반을 넘겼으면 다음 달로).
  화면 가운데에 있는 달이 "보고 있는 달"(ui.month)이 되어 제목과 흐리게 그릴 날짜가 정해진다.
  달 이동 · 오늘 · 날짜 찾아가기는 ui.jump 로 요청이 오고, 여기서 부드럽게 스크롤한다.
  막대를 끌어 다른 날짜로 옮기거나 끝을 끌어 기간을 조절할 수 있다.
  어느 날짜 위인지는 주 한 줄의 위치로 계산한다 (막대가 날짜 칸을 덮고 있어도 되도록).
-->
<script lang="ts">
  import { tick, untrack } from "svelte";
  import type { Task } from "$lib/api";
  import { addDays, addMonths, diffDays, monthStart, weekdayOrder, weekStart, WEEKDAYS, type ISODate } from "$lib/core/dates";
  import { expandSeries } from "$lib/core/repeat";
  import { filterTasks, movedRange, resizedRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui, type CalendarJump } from "$lib/state/ui.svelte";
  import WeekRow from "./WeekRow.svelte";
  import { BAR, fitWeek, monthOfWeek, revealTop, weekHeightFor, WEEKS_IN_VIEW } from "./weekModel";

  interface Props {
    /** 달력에 그릴 업무 (걸러 보기를 거친 것) */
    tasks: Task[];
  }
  let { tasks }: Props = $props();

  /** 처음에 그려 두는 범위: 보고 있는 달의 앞뒤로 이만큼의 주 */
  const AROUND = 26;
  /** 스크롤이 위 · 아래 끝에서 이만큼의 주 안으로 들어오면 그쪽에 주를 더 붙인다 */
  const EDGE_WEEKS = 8;

  let grid: HTMLDivElement | undefined = $state();
  let gridHeight = $state(0);
  // 그려 둔 주의 범위: first 부터 count 주. 끝에 다가가면 늘어난다.
  // ponytail: 늘리기만 하고 줄이지 않는다. 몇 년을 오가도 주 몇백 개라 괜찮다. 느려지면 화면 밖 주를 덜어 낸다.
  // svelte-ignore state_referenced_locally
  let first = $state(addDays(weekStart(ui.month, prefs.weekFirst), -7 * AROUND));
  let count = $state(AROUND * 2 + 6);
  /** 맨 위에 걸친 주의 번호(소수). 창 높이가 바뀌어 주 높이가 달라져도 같은 자리를 보게 한다. */
  let anchor = 0;
  /** 부드럽게 다가가는 중인 목적지(scrollTop). null 이면 멈춰 있다. */
  let glideTo: number | null = null;
  let glideFrame = 0;
  /** 지금 움직임이 달 이동처럼 이 코드가 시작한 것이다. 그동안은 제목을 바꾸지 않는다 (지나가는 달이 깜박이지 않게). */
  let jumping = false;
  let ready = false;
  /** 한 프레임에 남은 거리의 이만큼씩 다가간다. 클수록 빨리 멈춘다 (0.16 이면 약 0.4초) */
  const GLIDE_RATE = 0.16;
  /** 휠의 "줄" 단위 한 칸을 이만큼의 px 로 친다 */
  const LINE_PX = 40;
  /** 스크롤이 이만큼(ms) 멈춰 있으면 달의 첫 주로 맞춘다. 그 자리에서 더 굴릴 여유를 준다. */
  const SNAP_DELAY = 500;
  /** 휠 한 칸에 움직이는 거리를 Windows 설정값보다 이만큼 늘린다 (사용자 요청: 조금만 더 빠르게) */
  const WHEEL_SPEED = 1.2;
  /**
   * 휠 가속: 칸과 칸 사이가 WHEEL_FAST_MS 보다 짧게 이어지면 한 칸에 0.25 배씩 더 멀리 간다 (최대 4배).
   * 천천히 한 칸씩은 그대로, 빠르게 굴리면 멀리 간다.
   */
  const WHEEL_FAST_MS = 120;
  const WHEEL_ACCEL = 0.25;
  const WHEEL_MAX = 4;
  let lastNotch = 0;
  let streak = 0;
  let snapTimer = 0;
  /**
   * 달 경계 그림자에서 올라와 보일 달. 제목(ui.month)은 스크롤하는 동안 바로 바뀌지만,
   * 이것은 스크롤이 멈춰 달에 맞출 때(또는 달 이동이 끝날 때) 따라간다. 지나가는 달마다 그림자가 뒤집히지 않게.
   */
  // svelte-ignore state_referenced_locally
  let raised = $state(ui.month);
  const settle = () => (raised = ui.month);

  const weekHeight = $derived(weekHeightFor(gridHeight));
  const weekStarts = $derived(Array.from({ length: count }, (_, i) => addDays(first, i * 7)));
  // 주 높이에 따라 한 주에 그릴 수 있는 줄 수가 달라진다. 넘치는 것은 칸 맨 아래 "+N개" 로 표시된다 (fitWeek).
  // 기간을 조절하는 동안에는 저장 전이라도 끌고 있는 기간으로 그려 보여 준다.
  // 반복은 원본을 그려 둔 범위 안의 반복 날짜로 펼쳐 더한다 (저장된 것은 원본과 고친 날짜의 예외 건뿐).
  // 매일 반복은 건이 많아 계산이 무거우므로, 기간을 끄는 동안 다시 계산하지 않게 따로 둔다.
  const planned = $derived(expandSeries(filterTasks(data.series, ui), data.tasks, first, addDays(first, count * 7 - 1), data.isOffDay));
  const shown = $derived.by(() => {
    const r = drag.resizing;
    if (!r) return [...tasks, ...planned];
    const real = tasks.map((t) => (t.id === r.id ? { ...t, start: r.start, due: r.due } : t));
    return [...real, ...planned];
  });
  const weeks = $derived(weekStarts.map((ws) => fitWeek(shown, ws, weekHeight)));

  const indexOf = (date: ISODate): number => Math.floor(diffDays(first, date) / 7);

  /** 그 달의 첫 주가 맨 위에 오는 scrollTop */
  const monthTop = (month: ISODate): number => indexOf(weekStart(month, prefs.weekFirst)) * weekHeight;

  /** scrollTop 이 top 일 때 그 높이에 걸친 주의 첫날. 아직 그리지 않은 범위여도 계산한다. */
  const weekAt = (top: number): ISODate => addDays(first, Math.floor(top / weekHeight) * 7);

  /** 화면 가운데에 걸친 주의 달을 보고 있는 달로 삼는다. top 을 주면 그 자리에 갔을 때를 기준으로 한다. */
  function updateMonth(top = grid?.scrollTop ?? 0) {
    if (!grid) return;
    const month = monthOfWeek(weekAt(top + grid.clientHeight / 2));
    if (month !== ui.month) ui.month = month;
  }

  /**
   * 스크롤이 멈췄을 때: 가장 가까운 달의 첫 주로 마저 움직인다.
   * 이번 달 첫 주와 다음 달 첫 주 사이에서 절반을 넘겼으면 다음 달, 못 넘겼으면 이번 달로 돌아간다.
   */
  function snap() {
    if (!grid || glideTo !== null || drag.moving || drag.resizing) return;
    const now = grid.scrollTop;
    const here = monthOfWeek(weekAt(now));
    const top = [-1, 0, 1, 2]
      .map((n) => monthTop(addMonths(here, n)))
      .reduce((a, b) => (Math.abs(b - now) < Math.abs(a - now) ? b : a));
    if (Math.abs(top - now) >= 1) {
      updateMonth(top); // 제목은 움직이기 전에 바로 바꾼다
      glide(top, true);
    }
    settle();
  }

  /** 앞(위)에 주를 붙인다. 보던 자리가 밀려 내려가지 않게 붙인 만큼 스크롤 위치를 옮긴다. */
  async function prepend(weeks: number) {
    // 목적지는 first 와 같은 때 옮긴다. 그 사이에 휠이 다음 목적지를 계산해도 어긋나지 않게.
    first = addDays(first, -7 * weeks);
    count += weeks;
    if (glideTo !== null) glideTo += weeks * weekHeight;
    await tick();
    if (grid) grid.scrollTop += weeks * weekHeight;
  }

  async function extendNearEdges() {
    if (!grid) return;
    const edge = EDGE_WEEKS * weekHeight;
    if (grid.scrollTop < edge) await prepend(AROUND);
    else if (grid.scrollHeight - grid.scrollTop - grid.clientHeight < edge) count += AROUND;
  }

  function onscroll() {
    if (!grid) return;
    anchor = grid.scrollTop / weekHeight;
    extendNearEdges();
    if (jumping) return;
    updateMonth();
    clearTimeout(snapTimer);
    snapTimer = window.setTimeout(snap, SNAP_DELAY);
  }

  /** top 까지 부드럽게 움직인다. 이미 움직이는 중이면 목적지만 바꾼다. jump 는 달 이동처럼 이 코드가 시작한 움직임이다. */
  function glide(top: number, jump: boolean) {
    if (!grid) return;
    glideTo = top;
    jumping = jump;
    // 휠을 빠르게 여러 칸 굴려 목적지가 그려 둔 범위 밖이면 먼저 넓힌다 (다음 프레임 전에 그려진다).
    const below = Math.ceil(top / weekHeight) + WEEKS_IN_VIEW + EDGE_WEEKS - count;
    if (below > 0) count += below;
    if (top < EDGE_WEEKS * weekHeight) prepend(AROUND + Math.ceil(Math.max(0, -top) / weekHeight));
    if (!glideFrame) glideFrame = requestAnimationFrame(step);
  }

  function step() {
    glideFrame = 0;
    if (!grid || glideTo === null) return;
    const left = glideTo - grid.scrollTop;
    const before = grid.scrollTop;
    if (Math.abs(left) >= 1) grid.scrollTop += Math.sign(left) * Math.max(1, Math.abs(left) * GLIDE_RATE);
    // 다 왔거나 더 갈 수 없으면(목록 끝) 멈춘다.
    if (Math.abs(left) < 1 || grid.scrollTop === before) {
      glideTo = null;
      if (jumping) {
        jumping = false;
        updateMonth();
        settle();
        extendNearEdges();
      }
      return;
    }
    glideFrame = requestAnimationFrame(step);
  }

  /**
   * 마우스 휠 한 칸은 브라우저가 한 번에 뛰어넘을 수 있어서, 굴린 만큼을 직접 부드럽게 움직인다.
   * 한 칸의 px 는 Windows 의 "한 번에 스크롤할 줄 수" 설정에 따라 달라서(이 PC 는 2줄이라 66.7px) 거리로는 휠인지 가르지 않는다.
   * 휠 한 칸은 wheelDeltaY 가 120 의 배수로 오고, 터치패드는 잘게 나뉜 값으로 와서 그것으로 가른다.
   * 터치패드는 브라우저에 맡긴다. 어느 쪽이든 멈추면 snap 이 달에 맞춘다. Ctrl + 휠(확대)은 건드리지 않는다.
   */
  function onwheel(e: WheelEvent) {
    if (!grid || e.ctrlKey || e.deltaY === 0) return;
    // wheelDeltaY 는 표준에서 빠졌지만 WebView2(Chromium)는 보낸다. 휠과 터치패드를 가를 다른 값이 없다.
    const wheelDelta = (e as WheelEvent & { wheelDeltaY?: number }).wheelDeltaY ?? 0;
    const notch = e.deltaMode === WheelEvent.DOM_DELTA_LINE || (wheelDelta !== 0 && wheelDelta % 120 === 0);
    if (!notch) {
      // 터치패드로 다시 움직이기 시작하면 달 맞추기 중이던 움직임을 멈추고 손에 맡긴다.
      glideTo = null;
      jumping = false;
      return;
    }
    e.preventDefault();
    const lines = e.deltaMode === WheelEvent.DOM_DELTA_LINE;
    // 방향을 바꾸면 가속을 처음부터 다시 센다.
    const fast = e.timeStamp - lastNotch < WHEEL_FAST_MS && Math.sign(e.deltaY) === Math.sign((glideTo ?? grid.scrollTop) - grid.scrollTop);
    streak = fast ? streak + 1 : 0;
    lastNotch = e.timeStamp;
    const accel = Math.min(WHEEL_MAX, 1 + streak * WHEEL_ACCEL);
    glide((glideTo ?? grid.scrollTop) + e.deltaY * (lines ? LINE_PX : 1) * WHEEL_SPEED * accel, false);
  }

  // 휠을 직접 처리하려면 기본 동작을 막아야 하므로 passive 가 아닌 리스너로 붙인다.
  $effect(() => {
    const el = grid;
    if (!el) return;
    el.addEventListener("wheel", onwheel, { passive: false });
    return () => {
      el.removeEventListener("wheel", onwheel);
      cancelAnimationFrame(glideFrame);
      clearTimeout(snapTimer);
    };
  });

  /** 이동 요청을 처리한다: 목적지 둘레까지 주를 그려 두고 부드럽게 스크롤한다. */
  async function go(jump: CalendarJump) {
    if (!grid) return;
    const target = weekStart(jump.mode === "month" ? monthStart(jump.date) : jump.date, prefs.weekFirst);
    const before = diffDays(target, first) / 7 + EDGE_WEEKS;
    if (before > 0) await prepend(Math.ceil(before));
    const after = indexOf(target) + EDGE_WEEKS + 6 - count;
    if (after > 0) {
      count += after;
      await tick();
    }
    const index = indexOf(target);
    let top = jump.mode === "month" ? index * weekHeight : revealTop(index, weekHeight, grid.scrollTop, grid.clientHeight);
    // 안 보이는 날짜를 찾아갈 때도 그 날이 함께 보이면 달의 첫 주에 멈춘다 (멈춘 모양을 늘 같게).
    if (jump.mode === "reveal" && top !== null) {
      const start = monthTop(monthStart(jump.date));
      if (index * weekHeight - start < WEEKS_IN_VIEW * weekHeight) top = start;
    }
    if (top === null || Math.abs(top - grid.scrollTop) < 1) {
      updateMonth();
      settle();
      return;
    }
    glide(top, true);
  }

  // 처음 그릴 때: 보고 있는 달의 첫 주를 맨 위에 둔다.
  // anchor 도 함께 맞춘다. 같은 때 도는 아래 "주 높이가 바뀌면" 효과가 anchor 로 위치를 다시 잡기 때문이다.
  $effect(() => {
    if (!grid || gridHeight === 0 || ready) return;
    ready = true;
    untrack(() => {
      anchor = indexOf(weekStart(ui.month, prefs.weekFirst));
      if (grid) grid.scrollTop = anchor * weekHeight;
    });
  });

  // 창 높이가 바뀌어 주 높이가 달라지면, 보던 주가 계속 맨 위에 있게 한다.
  $effect(() => {
    const height = weekHeight;
    untrack(() => {
      if (ready && grid) grid.scrollTop = anchor * height;
    });
  });

  // 달 이동 · 오늘 · 날짜 찾아가기 요청
  $effect(() => {
    const jump = ui.jump;
    if (!jump || gridHeight === 0) return;
    untrack(() => {
      ui.jump = null;
      tick().then(() => go(jump));
    });
  });

  // 주 시작 요일을 바꾸면 범위의 첫날을 새 요일에 맞춘다.
  $effect(() => {
    const weekFirst = prefs.weekFirst;
    untrack(() => {
      const aligned = weekStart(first, weekFirst);
      if (aligned !== first) first = aligned;
    });
  });

  /**
   * 화면 좌표가 어느 날짜 위인지. 달력 밖이면 null.
   * 주는 모두 weekHeight 높이로 쌓여 있으므로 주마다 위치를 읽지 않고 계산한다 (끄는 동안 이벤트마다 부른다).
   */
  function dateAt(x: number, y: number): ISODate | null {
    if (!grid) return null;
    const box = grid.getBoundingClientRect();
    if (y < box.top || y >= box.bottom || x < box.left || x >= box.right) return null;
    const index = Math.floor((y - box.top + grid.scrollTop) / weekHeight);
    if (index < 0 || index >= count) return null;
    return addDays(first, index * 7 + Math.min(6, Math.floor((x - box.left) / (box.width / 7))));
  }

  /* 옮기기: 막대나 오른쪽 칸의 줄을 끌어다 날짜에 놓는다 */

  function ondragover(e: DragEvent) {
    const moving = drag.moving;
    if (!moving) return;
    const date = dateAt(e.clientX, e.clientY);
    if (!date) return drag.hover(null);
    e.preventDefault(); // 여기에 놓을 수 있다고 브라우저에 알린다
    drag.hover(movedRange(moving.task, moving.grab, date));
  }

  function ondragleave(e: DragEvent) {
    if (!(e.relatedTarget instanceof Node) || !grid?.contains(e.relatedTarget)) drag.hover(null);
  }

  function ondrop(e: DragEvent) {
    const moving = drag.moving;
    const target = drag.target;
    if (!moving) return;
    e.preventDefault();
    drag.endMove();
    // 바로 옮기지 않고 놓은 자리에 이동 · 복사를 묻는다 (DropMenu). 제자리에 놓았으면 아무것도 하지 않는다.
    if (target && (target.start !== moving.task.start || target.due !== moving.task.due)) {
      drag.dropped = { task: moving.task, range: target, x: e.clientX, y: e.clientY };
    }
  }

  /* 기간 조절: 막대 끝을 누른 채 움직인다 (누르는 것은 TaskBar, 움직임과 놓기는 창 전체에서 받는다) */

  function onpointermove(e: PointerEvent) {
    const r = drag.resizing;
    if (!r) return;
    const date = dateAt(e.clientX, e.clientY);
    if (!date) return;
    const next = resizedRange(r, r.edge, date);
    if (next.start !== r.start || next.due !== r.due) drag.resizing = { ...r, ...next };
  }

  async function onpointerup() {
    const r = drag.resizing;
    if (!r) return;
    const before = tasks.find((t) => t.id === r.id);
    if (before && (before.start !== r.start || before.due !== r.due)) {
      // 미리 보기를 걷기 전에 바뀐 기간이 든 목록을 기다린다. 그러지 않으면 막대가 잠깐 옛 기간으로 돌아갔다 온다.
      // Go 가 기간을 고쳐 저장할 수도 있으므로 「끌기 전과 달라졌는지」로 본다.
      if (await actions.setRange(r.id, r)) await data.whenListed((list) => list.some((t) => t.id === r.id && (t.start !== before.start || t.due !== before.due)));
    }
    drag.resizing = null;
  }
</script>

<svelte:window {onpointermove} {onpointerup} onpointercancel={onpointerup} />

<div class="calendar" style:--bar-h="{BAR.height}px" style:--bar-gap="{BAR.gap}px" style:--bars-top="{BAR.top}px" style:--week-h="{weekHeight}px" data-keep-selection>
  <div class="weekdays">
    {#each weekdayOrder(prefs.weekFirst) as day (day)}
      <span class:sat={day === 6} class:sun={day === 0}>{WEEKDAYS[day]}</span>
    {/each}
  </div>
  <!-- 끌어다 놓는 자리는 마우스 전용이다. 키보드로는 상세의 날짜 칸에서 날짜를 바꾼다 -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="grid"
    class:resizing={drag.resizing !== null}
    bind:this={grid}
    bind:clientHeight={gridHeight}
    {onscroll}
    {ondragover}
    {ondragleave}
    {ondrop}
  >
    {#each weeks as week (week.ws)}
      <WeekRow {week} month={ui.month} {raised} today={clock.today} />
    {/each}
  </div>
</div>

<style>
  .calendar {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    flex: 1;
    user-select: none;
  }
  .weekdays {
    flex: none;
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    font-size: 12.5px;
    color: var(--tx-3);
  }
  .weekdays span {
    padding: 0 18px 10px;
  }
  .sat {
    color: var(--sat);
  }
  .sun {
    color: var(--sun);
  }
  .grid {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow-y: auto;
    /* 앞에 주를 붙일 때 위치는 이 코드가 직접 옮긴다. 브라우저가 따로 옮기면 두 번 움직인다 */
    overflow-anchor: none;
    /* 끝없이 이어지는 목록이라 스크롤 막대의 위치는 뜻이 없다. 숨긴다 */
    scrollbar-width: none;
  }
  /* 기간을 조절하는 동안에는 어디에 있든 좌우 조절 커서를 보여 준다 */
  .resizing,
  .resizing :global(*) {
    cursor: ew-resize !important;
  }
</style>
