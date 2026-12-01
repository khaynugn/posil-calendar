<!-- 달력 화면: 머리 줄(달 이동 · 할 일 추가)과 월 달력 -->
<script lang="ts">
  import { addMonths, monthStart, toDate } from "$lib/core/dates";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import QuickAdd from "$features/quickadd/QuickAdd.svelte";
  import MonthGrid from "./MonthGrid.svelte";

  let month = $state(monthStart(clock.today));
  let quickAdd: ReturnType<typeof QuickAdd> | undefined = $state();

  const shown = $derived(toDate(month));

  /** 전역 단축키를 본 창에서 눌렀을 때: 창을 따로 띄우지 않고 이 입력 칸을 쓴다. */
  export function focusQuickAdd() {
    quickAdd?.focus();
  }
</script>

<section class="view">
  <header class="head">
    <h2>{shown.getMonth() + 1}월<span>{shown.getFullYear()}</span></h2>
    <button class="icon-button" title="이전 달" onclick={() => (month = addMonths(month, -1))}><Icon name="chevronLeft" /></button>
    <button class="icon-button" title="다음 달" onclick={() => (month = addMonths(month, 1))}><Icon name="chevronRight" /></button>
    <button class="text-button" onclick={() => (month = monthStart(clock.today))}>오늘</button>
    <div class="add"><QuickAdd bind:this={quickAdd} /></div>
  </header>
  <MonthGrid {month} tasks={data.tasks} />
</section>

<style>
  .view {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    flex: 1;
  }
  .head {
    flex: none;
    display: flex;
    align-items: center;
    gap: 8px;
    height: 88px;
    padding: 0 24px 0 32px;
  }
  h2 {
    margin: 0 12px 0 0;
    font-size: 24px;
    font-weight: 700;
    white-space: nowrap;
  }
  h2 span {
    margin-left: 9px;
    font-weight: 400;
    color: var(--tx-3);
  }
  .icon-button {
    flex: none;
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: 11px;
    color: var(--tx-2);
  }
  .text-button {
    height: 36px;
    padding: 0 13px;
    border-radius: 11px;
    font-size: 14px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .icon-button:hover,
  .text-button:hover {
    background: var(--fill);
    color: var(--tx);
  }
  .add {
    flex: 1;
    display: flex;
    min-width: 400px;
    max-width: 620px;
    margin: 0 auto;
  }
</style>
