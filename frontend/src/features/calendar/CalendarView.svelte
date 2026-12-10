<!-- 달력 화면: 머리 줄(달 이동 · 할 일 추가 · 완료 숨기기)과 월 달력 -->
<script lang="ts">
  import { untrack } from "svelte";
  import { fly } from "svelte/transition";
  import { toDate } from "$lib/core/dates";
  import { calendarItems, filterTasks } from "$lib/core/tasks";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import TextButton from "$lib/ui/TextButton.svelte";
  import QuickAdd from "$features/quickadd/QuickAdd.svelte";
  import MonthPicker from "$lib/ui/MonthPicker.svelte";
  import { escapeCloses } from "$lib/ui/escape";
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
  const tasks = $derived(calendarItems(filterTasks(data.tasks, ui)));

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

  const onWindowKeydown = escapeCloses(
    () => picking,
    () => (picking = false),
  );

  /** 전역 단축키를 본 창에서 눌렀을 때: 창을 따로 띄우지 않고 이 입력 칸을 쓴다. */
  export function focusQuickAdd() {
    quickAdd?.focus();
  }
</script>

<svelte:window onclick={onWindowClick} onkeydowncapture={onWindowKeydown} />

<section class="view">
  <!--
    머리 줄은 왼쪽 · 가운데 · 오른쪽 세 칸이다. 양옆 칸의 너비를 같게 고정해서 입력 칸이 달력의 정가운데에 온다.
    달력이 좁아지면 가운데 맞추기를 그만두고 양옆을 내용 너비로 줄여 한 줄을 지킨다.
  -->
  <header class="head">
    <!-- 달 이름 양옆에 이전 달 · 다음 달 화살표 -->
    <div class="side left">
      <IconButton icon="chevronLeft" title="이전 달" onclick={() => ui.shiftMonth(-1)} />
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
      <IconButton icon="chevronRight" title="다음 달" onclick={() => ui.shiftMonth(1)} />
    </div>
    <div class="add">
      <QuickAdd bind:this={quickAdd} onadded={(task) => ui.showDay(task.start)} />
    </div>
    <div class="side right">
      <TextButton onclick={() => ui.goToday()}>오늘</TextButton>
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
      양옆 칸은 내용이 더 긴 왼쪽(화살표 · "12월 2026" · 화살표)에 맞춘 같은 너비다.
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
    gap: 2px;
  }
  .right {
    justify-content: flex-end;
    gap: 2px;
  }
  .anchor {
    position: relative;
    flex: none;
  }
  h2 {
    margin: 0;
    font-size: 24px;
    font-weight: 700;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .title {
    /* 달이 바뀌어도 양옆 화살표가 움직이지 않게 너비를 고정하고 이름을 가운데에 둔다. 가장 넓은 "12월 2026" 이 120px 이다 */
    width: 129px;
    /* 바뀌는 동안 나가는 이름과 들어오는 이름을 같은 자리에 겹쳐 두고, 위아래로 삐져나온 부분은 가린다 */
    display: grid;
    overflow: hidden;
    font-weight: inherit;
    text-align: center;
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
  /* 입력 상자(47px)를 88px 머리 줄 가운데에 그대로 두면 0.5px 자리에 걸려 칩 · 단추의 바탕 끝과 글자가 흐려진다. 아래 여백 1px 로 정수 자리(20px)에 둔다 */
  .add {
    display: flex;
    min-width: 0;
    margin-bottom: 1px;
  }

  /*
    양옆을 같은 너비로 두면 입력 칸이 너무 좁아지는 너비: 양옆을 내용 너비로 줄이고 입력 칸이 남는 자리를 다 쓴다.
  */
  @container calendar (max-width: 980px) {
    .head {
      grid-template-columns: auto minmax(0, 1fr) auto;
      justify-content: normal;
      column-gap: 12px;
    }
  }
</style>
