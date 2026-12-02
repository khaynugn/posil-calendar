<!--
  달력. 주가 위아래로 이어지고, 휠을 굴린 만큼 부드럽게 움직인다.
  스크롤이 멈추면 가장 가까운 달의 첫 주가 맨 위에 오도록 마저 움직인다 (조금만 굴렸으면 그 방향의 다음 달로).
  화면 가운데에 있는 달이 "보고 있는 달"(ui.month)이 되어 제목과 흐리게 그릴 날짜가 정해진다.
  달 이동 · 오늘 · 날짜 찾아가기는 ui.jump 로 요청이 오고, 여기서 부드럽게 스크롤한다.
  막대를 끌어 다른 날짜로 옮기거나 끝을 끌어 기간을 조절할 수 있다.
  어느 날짜 위인지는 주 한 줄의 위치로 계산한다 (막대가 날짜 칸을 덮고 있어도 되도록).
-->
<script lang="ts">
  import { tick, untrack } from "svelte";
  import type { Task } from "$lib/api";
  import { addDays, addMonths, diffDays, monthStart, weekdayOrder, weekStart, WEEKDAYS, type ISODate } from "$lib/core/dates";
  import { movedRange, resizedRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui, type CalendarJump } from "$lib/state/ui.svelte";
  import WeekRow from "./WeekRow.svelte";
  import { BAR, buildWeek, lanesThatFit, monthOfWeek, revealTop, weekHeightFor, WEEKS_IN_VIEW } from "./weekModel";

  interface Props {
    /** 달력에 그릴 업무 · 일정 (걸러 보기를 거친 것) */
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
  /** 한 프레임에 남은 거리의 이만큼씩 다가간다. 클수록 빨리 멈춘다 (0.2 면 약 0.3초) */
  const GLIDE_RATE = 0.2;
  /** 휠의 "줄" 단위 한 칸을 이만큼의 px 로 친다 */
  const LINE_PX = 40;
  /** 스크롤이 이만큼(ms) 멈춰 있으면 달의 첫 주로 맞춘다 */
  const SNAP_DELAY = 180;
  let snapTimer = 0;
  /** 마지막으로 맞춰 멈춘 자리(맨 위 주의 번호). 조금만 굴렸을 때 어느 쪽으로 가려 했는지 이것과 비교해 안다. */
  let restWeek = 0;

  const isOff = $derived(prefs.skipOffDays ? data.isOffDay : () => false);
  const weekHeight = $derived(weekHeightFor(gridHeight));
  const weekStarts = $derived(Array.from({ length: count }, (_, i) => addDays(first, i * 7)));
  // 주 높이에 따라 한 주에 그릴 수 있는 줄 수가 달라진다. 넘치는 것은 날짜 옆 "+N" 으로 표시된다.
  const maxLanes = $derived(lanesThatFit(weekHeight));
  // 기간을 조절하는 동안에는 저장 전이라도 끌고 있는 기간으로 그려 보여 준다.
  const shown = $derived.by(() => {
    const r = drag.resizing;
    return r ? tasks.map((t) => (t.id === r.id ? { ...t, start: r.start, due: r.due } : t)) : tasks;
  });
  const weeks = $derived(weekStarts.map((ws) => buildWeek(shown, ws, maxLanes, isOff)));

  const indexOf = (date: ISODate): number => Math.floor(diffDays(first, date) / 7);

  /** 그 달의 첫 주가 맨 위에 오는 scrollTop */
  const monthTop = (month: ISODate): number => indexOf(weekStart(month, prefs.weekFirst)) * weekHeight;

  /** 화면 가운데에 걸친 주의 달을 보고 있는 달로 삼는다. top 을 주면 그 자리에 갔을 때를 기준으로 한다. */
  function updateMonth(top = grid?.scrollTop ?? 0) {
    if (!grid) return;
    const ws = weekStarts[Math.floor((top + grid.clientHeight / 2) / weekHeight)];
    if (ws && monthOfWeek(ws) !== ui.month) ui.month = monthOfWeek(ws);
  }

  /** 스크롤이 멈췄을 때: 가장 가까운 달의 첫 주로 마저 움직인다. */
  function snap() {
    if (!grid || glideTo !== null || drag.moving || drag.resizing) return;
    const now = grid.scrollTop;
    const here = monthOfWeek(weekStarts[Math.floor(now / weekHeight)] ?? first);
    const tops = [-1, 0, 1, 2].map((n) => monthTop(addMonths(here, n)));
    let top = tops.reduce((a, b) => (Math.abs(b - now) < Math.abs(a - now) ? b : a));
    // 휠 한두 칸처럼 조금만 굴리면 가장 가까운 자리가 떠나온 자리라 제자리로 돌아간다. 반 주 넘게 움직였으면 그 방향의 다음 달로 보낸다.
    const rest = restWeek * weekHeight;
    if (Math.abs(top - rest) < 1 && Math.abs(now - rest) >= weekHeight / 2) {
      const ahead = now > rest ? tops.filter((t) => t > now) : tops.filter((t) => t < now);
      if (ahead.length) top = now > rest ? Math.min(...ahead) : Math.max(...ahead);
    }
    if (Math.abs(top - now) < 1) {
      restWeek = now / weekHeight;
      return;
    }
    updateMonth(top); // 제목은 움직이기 전에 바로 바꾼다
    glide(top, true);
  }

  /** 앞(위)에 주를 붙인다. 보던 자리가 밀려 내려가지 않게 붙인 만큼 스크롤 위치를 옮긴다. */
  async function prepend(weeks: number) {
    first = addDays(first, -7 * weeks);
    count += weeks;
    await tick();
    if (!grid) return;
    grid.scrollTop += weeks * weekHeight;
    if (glideTo !== null) glideTo += weeks * weekHeight;
    restWeek += weeks;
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
    if (jumping) return;
    updateMonth();
    extendNearEdges();
    clearTimeout(snapTimer);
    snapTimer = window.setTimeout(snap, SNAP_DELAY);
  }

  /** top 까지 부드럽게 움직인다. 이미 움직이는 중이면 목적지만 바꾼다. jump 는 달 이동처럼 이 코드가 시작한 움직임이다. */
  function glide(top: number, jump: boolean) {
    if (!grid) return;
    glideTo = Math.max(0, Math.min(top, grid.scrollHeight - grid.clientHeight));
    jumping = jump;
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
        restWeek = grid.scrollTop / weekHeight;
        updateMonth();
        extendNearEdges();
      }
      return;
    }
    glideFrame = requestAnimationFrame(step);
  }

  /**
   * 마우스 휠 한 칸은 브라우저가 한 번에 뛰어넘을 수 있어서 직접 부드럽게 움직인다.
   * 터치패드는 이미 잘게 나뉘어 오므로(소수 · 작은 값) 브라우저에 맡긴다. Ctrl + 휠(확대)도 건드리지 않는다.
   */
  function onwheel(e: WheelEvent) {
    if (!grid || e.ctrlKey || e.deltaY === 0) return;
    const lines = e.deltaMode === WheelEvent.DOM_DELTA_LINE;
    if (!lines && (Math.abs(e.deltaY) < 50 || !Number.isInteger(e.deltaY))) {
      // 터치패드로 다시 움직이기 시작하면 달 맞추기 중이던 움직임을 멈추고 손에 맡긴다.
      glideTo = null;
      jumping = false;
      return;
    }
    e.preventDefault();
    glide((glideTo ?? grid.scrollTop) + e.deltaY * (lines ? LINE_PX : 1), false);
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
      anchor = restWeek = indexOf(weekStart(ui.month, prefs.weekFirst));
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

  /** 화면 좌표가 어느 날짜 위인지. 달력 밖이면 null */
  function dateAt(x: number, y: number): ISODate | null {
    for (const week of grid?.querySelectorAll<HTMLElement>("[data-ws]") ?? []) {
      const box = week.getBoundingClientRect();
      if (y < box.top || y >= box.bottom || x < box.left || x >= box.right) continue;
      return addDays(week.dataset.ws ?? "", Math.min(6, Math.floor((x - box.left) / (box.width / 7))));
    }
    return null;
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
    if (target && (target.start !== moving.task.start || target.due !== moving.task.due)) actions.setRange(moving.task.id, target);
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
      await actions.setRange(r.id, r);
      // 미리 보기를 걷기 전에 목록을 먼저 새로 읽는다. 그러지 않으면 막대가 잠깐 옛 기간으로 돌아갔다 온다.
      await data.reloadTasks();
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
      <WeekRow {week} month={ui.month} today={clock.today} />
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
