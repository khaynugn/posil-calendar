<!-- 달력 화면: 머리 줄(달 이동 · 할 일 추가 · 완료 숨기기)과 월 달력 -->
<script lang="ts">
  import { untrack } from "svelte";
  import { fly } from "svelte/transition";
  import { toDate } from "$lib/core/dates";
  import { calendarItems, withChip } from "$lib/core/tasks";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import TextButton from "$lib/ui/TextButton.svelte";
  import QuickAdd from "$features/quickadd/QuickAdd.svelte";
  import MonthPicker from "$lib/ui/MonthPicker.svelte";
  import MonthGrid from "./MonthGrid.svelte";

  let quickAdd: ReturnType<typeof QuickAdd> | undefined = $state();

  const shown = $derived(toDate(ui.month));
  // 달 이름이 바뀔 때 다음 달이면 아래에서 올라오고, 이전 달이면 위에서 내려온다.
  // 전환 값은 전환이 시작될 때 읽히므로, 화면을 고치기 전에(pre) 방향을 정해 둔다.
  let lastMonth = untrack(() => ui.month);
  let dir = $state(1);
  $effect.pre(() => {
    const month = ui.month;
    if (month !== lastMonth) dir = month > lastMonth ? 1 : -1;
    lastMonth = month;
  });
  const tasks = $derived(calendarItems(withChip(data.tasks, ui.chipId), ui.hideDone));

  // 제목을 누르면 뜨는 달 목록
  let picking = $state(false);
  let anchor: HTMLDivElement | undefined = $state();

  function pickMonth(month: string) {
    picking = false;
    ui.showMonth(month);
  }

  /** 목록과 제목 바깥을 누르면 닫는다. */
  function onWindowClick(e: MouseEvent) {
    if (picking && !(e.target instanceof Node && anchor?.contains(e.target))) picking = false;
  }

  /** 목록이 열려 있을 때의 Esc 는 목록만 닫는다. 창의 다른 Esc 처리(상세 닫기 등)보다 먼저 받는다. */
  function onWindowKeydown(e: KeyboardEvent) {
    if (!picking || e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    picking = false;
  }

  /** 전역 단축키를 본 창에서 눌렀을 때: 창을 따로 띄우지 않고 이 입력 칸을 쓴다. */
  export function focusQuickAdd() {
    quickAdd?.focus();
  }
</script>

<svelte:window onclick={onWindowClick} onkeydowncapture={onWindowKeydown} />

<section class="view">
  <!--
    머리 줄은 왼쪽 · 가운데 · 오른쪽 세 칸이다. 양옆 칸의 너비를 같게 고정해서 입력 칸이 달력의 정가운데에 온다.
    달력이 좁아지면 입력 칸을 아랫줄로 내려서, 좁아도 가운데를 지킨다.
  -->
  <header class="head">
    <div class="side left">
      <!-- data-keep-selection: 달 목록을 누르는 것은 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
      <div class="anchor" bind:this={anchor} data-keep-selection>
        <h2>
          <button type="button" class="title" title="달 고르기" aria-expanded={picking} onclick={() => (picking = !picking)}>
            {#key ui.month}
              <span class="ym" in:fly={{ y: 14 * dir, duration: 220 }} out:fly={{ y: -14 * dir, duration: 220 }}>
                {shown.getMonth() + 1}월<span class="year">{shown.getFullYear()}</span>
              </span>
            {/key}
          </button>
        </h2>
        {#if picking}
          <MonthPicker value={ui.month} today={clock.today} onpick={pickMonth} />
        {/if}
      </div>
      <IconButton icon="chevronLeft" title="이전 달" onclick={() => ui.shiftMonth(-1)} />
      <IconButton icon="chevronRight" title="다음 달" onclick={() => ui.shiftMonth(1)} />
    </div>
    <div class="add">
      <!-- 날짜 없이 적은 일정은 보고 있던 날짜에 넣는다 -->
      <QuickAdd bind:this={quickAdd} eventDay={ui.day ?? clock.today} onadded={(task) => ui.showDay(task.start)} />
    </div>
    <div class="side right">
      <TextButton onclick={() => ui.goToday()}>오늘</TextButton>
      <TextButton icon={ui.hideDone ? "eyeOff" : "eye"} active={ui.hideDone} onclick={() => (ui.hideDone = !ui.hideDone)}>
        {ui.hideDone ? "완료 보이기" : "완료 숨기기"}
      </TextButton>
      <IconButton icon="panelRight" title={ui.panelOpen ? "오른쪽 칸 접기" : "오른쪽 칸 펴기"} active={ui.panelOpen} onclick={() => ui.togglePanel()} />
    </div>
  </header>
  <MonthGrid {tasks} />
</section>

<style>
  .view {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    container: calendar / inline-size;
  }
  .head {
    flex: none;
    display: grid;
    /*
      양옆 칸은 내용이 더 긴 왼쪽("12월 2026" + 화살표 둘)에 맞춘 같은 너비다.
      내용 너비에 맡기면 왼쪽이 오른쪽보다 넓어져 입력 칸이 그만큼 오른쪽으로 밀린다.
    */
    grid-template-columns: var(--side) minmax(0, 620px) var(--side);
    justify-content: space-between;
    align-items: center;
    column-gap: 16px;
    min-height: 88px;
    padding: 0 24px;
    --side: 228px;
  }
  .side {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .right {
    justify-content: flex-end;
    gap: 2px;
  }
  .anchor {
    position: relative;
    flex: none;
    margin-right: 12px;
  }
  h2 {
    margin: 0;
    font-size: 24px;
    font-weight: 700;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .title {
    /* 달이 바뀌어도 옆의 화살표가 움직이지 않게 너비를 고정한다. 가장 넓은 "12월 2026" 이 120px 이다 */
    width: 121px;
    /* 바뀌는 동안 나가는 이름과 들어오는 이름을 같은 자리에 겹쳐 두고, 위아래로 삐져나온 부분은 가린다 */
    display: grid;
    overflow: hidden;
    font-weight: inherit;
    text-align: left;
    border-radius: 8px;
  }
  .title:hover .year,
  .title[aria-expanded="true"] .year {
    color: var(--tx-2);
  }
  .ym {
    grid-area: 1 / 1;
  }
  .year {
    margin-left: 9px;
    font-weight: 400;
    color: var(--tx-3);
    transition: color 0.15s;
  }
  .add {
    display: flex;
    min-width: 0;
  }

  /* 한 줄에 두면 입력 칸이 너무 좁아지는 너비: 달 이동과 버튼을 윗줄에, 입력 칸을 아랫줄 가운데에 둔다 */
  @container calendar (max-width: 980px) {
    .head {
      grid-template-columns: 1fr auto;
      justify-content: normal;
      row-gap: 8px;
      /* 윗줄(달 이름)의 가운데가 오른쪽 칸 머리 줄(88px)의 가운데와 같은 높이에 오도록 위를 띄운다 */
      padding-top: 26px;
      padding-bottom: 16px;
    }
    .add {
      grid-row: 2;
      grid-column: 1 / -1;
      justify-self: center;
      width: min(100%, 620px);
    }
  }
</style>
