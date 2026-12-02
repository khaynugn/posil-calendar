<!--
  버튼 바로 아래에 뜨는 달 목록. 연도별로 묶은 달을 한 줄로 늘어놓고, 스크롤해서 달 하나를 고른다.
  부모는 position: relative 인 자리에 이 부품을 넣는다.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { addMonths, monthStart, type ISODate } from "$lib/core/dates";

  interface Props {
    /** 지금 보고 있는 달 (그 달의 1일) */
    value: ISODate;
    today: ISODate;
    onpick: (month: ISODate) => void;
  }
  let { value, today, onpick }: Props = $props();

  // 보고 있는 달과 오늘 가운데 이른 해의 5년 전부터 늦은 해의 5년 뒤까지.
  // ponytail: 범위가 고정이다. 더 먼 해가 필요해지면 끝에 닿을 때 해를 이어 붙인다.
  const SPAN = 5;
  const thisMonth = $derived(monthStart(today));
  // 목록은 열 때 한 번만 만든다. 연 채로 보고 있는 달이 바뀌어도 목록이 흔들리지 않게.
  // svelte-ignore state_referenced_locally
  const years = (() => {
    const a = Number(value.slice(0, 4));
    const b = Number(today.slice(0, 4));
    const from = Math.min(a, b) - SPAN;
    return Array.from({ length: Math.max(a, b) + SPAN - from + 1 }, (_, i) => from + i);
  })();
  const monthsOf = (year: number) => Array.from({ length: 12 }, (_, i) => addMonths(`${year}-01-01`, i));

  let list: HTMLDivElement | undefined = $state();

  // 처음 열 때 보고 있는 달이 목록 가운데에 오게 한다 (움직임 없이 바로).
  onMount(() => {
    const item = list?.querySelector<HTMLElement>("[aria-current]");
    if (list && item) list.scrollTop = item.offsetTop - list.clientHeight / 2 + item.offsetHeight / 2;
  });
</script>

<div class="picker" role="dialog" aria-label="달 고르기">
  <div class="list" bind:this={list}>
    {#each years as year (year)}
      <!-- 해마다 묶어야 위에 붙은 해 이름이 다음 해에 밀려 올라간다 (겹치지 않고) -->
      <section>
        <div class="year">{year}년</div>
        {#each monthsOf(year) as m (m)}
          <button
            type="button"
            class:this-month={m === thisMonth}
            aria-current={m === value ? "true" : undefined}
            onclick={() => onpick(m)}
          >
            {Number(m.slice(5, 7))}월
          </button>
        {/each}
      </section>
    {/each}
  </div>
</div>

<style>
  .picker {
    position: absolute;
    top: calc(100% + 10px);
    left: 0;
    z-index: 8;
    width: 168px;
    padding: 6px;
    border-radius: 16px;
    background: var(--surface);
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.06),
      0 18px 44px rgb(16 24 40 / 0.18);
    animation: drop 0.24s cubic-bezier(0.2, 0.9, 0.3, 1) both;
    color: var(--tx);
    font-size: 14px;
    font-weight: 400;
    cursor: default;
  }
  @keyframes drop {
    from {
      opacity: 0;
      transform: translateY(-8px) scale(0.96);
    }
  }
  .list {
    position: relative;
    height: 336px;
    overflow-y: auto;
    overscroll-behavior: contain;
    scroll-behavior: smooth;
    scrollbar-width: thin;
  }
  /* 스크롤해도 지금 어느 해를 보는지 알 수 있게 해 이름을 위에 붙여 둔다 */
  .year {
    position: sticky;
    top: 0;
    z-index: 1;
    padding: 8px 12px 6px;
    background: var(--surface);
    font-size: 12.5px;
    font-weight: 700;
    color: var(--tx-3);
  }
  button {
    display: block;
    width: 100%;
    height: 36px;
    padding: 0 14px;
    border-radius: 10px;
    text-align: left;
    font-variant-numeric: tabular-nums;
  }
  button:hover {
    background: var(--fill);
  }
  .this-month {
    box-shadow: inset 0 0 0 1.5px var(--ac);
    font-weight: 700;
  }
  [aria-current],
  [aria-current]:hover {
    background: var(--ring);
    color: #fff;
    font-weight: 700;
    box-shadow: none;
  }
</style>
