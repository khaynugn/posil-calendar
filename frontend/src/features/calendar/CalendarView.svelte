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

  /** 전역 단축키를 본 창에서 눌렀을 때: 창을 따로 띄우지 않고 이 입력 칸을 쓴다. */
  export function focusQuickAdd() {
    quickAdd?.focus();
  }
</script>

<section class="view">
  <!--
    머리 줄은 왼쪽 · 가운데 · 오른쪽 세 칸이다. 양옆 칸의 너비를 같게 고정해서 입력 칸이 달력의 정가운데에 온다.
    달력이 좁아지면 입력 칸을 아랫줄로 내려서, 좁아도 가운데를 지킨다.
  -->
  <header class="head">
    <div class="side left">
      <h2>
        {#key ui.month}
          <span class="ym" in:fly={{ y: 14 * dir, duration: 220 }} out:fly={{ y: -14 * dir, duration: 220 }}>
            {shown.getMonth() + 1}월<span class="year">{shown.getFullYear()}</span>
          </span>
        {/key}
      </h2>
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
  h2 {
    margin: 0 12px 0 0;
    font-size: 24px;
    font-weight: 700;
    white-space: nowrap;
    /* 달이 바뀌어도 옆의 화살표가 움직이지 않게 너비를 고정한다. 가장 넓은 "12월 2026" 이 120px 이다 */
    flex: none;
    width: 121px;
    font-variant-numeric: tabular-nums;
    /* 바뀌는 동안 나가는 이름과 들어오는 이름을 같은 자리에 겹쳐 두고, 위아래로 삐져나온 부분은 가린다 */
    display: grid;
    overflow: hidden;
  }
  .ym {
    grid-area: 1 / 1;
  }
  .year {
    margin-left: 9px;
    font-weight: 400;
    color: var(--tx-3);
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
