<!--
  작은 달력. 날짜 하나를 고른다.
  기본은 버튼 바로 아래에 뜨는 모양이라 부모는 position: relative 인 자리에 이 부품을 넣는다.
  inline 이면 떠 있지 않고 놓인 자리에 펼쳐진다 (스크롤되는 좁은 칸 안에서 잘리지 않게).
  min 을 주면 그보다 이른 날짜는 누를 수 없다 (마감일은 시작일보다 이를 수 없다).
  span 을 주면 머리 줄에 「기간」 스위치가 생긴다 (꺼져 있으면 하루를 고른다). 켜면 머리 줄 아래에 시작일 · 마감일 칸이 나오고,
  다음에 누르는 날짜가 들어갈 칸을 보라색으로 표시한다. 이 부품은 누른 날짜를 알려 주기만 하고, 값을 바꾸는 것은 쓰는 쪽이 한다.
-->
<script lang="ts">
  import { addDays, addMonths, mdw, monthStart, monthWeeks, toDate, weekday, weekdayOrder, WEEKDAYS, type ISODate, type WeekFirst } from "$lib/core/dates";
  import ChipPill from "./ChipPill.svelte";
  import IconButton from "./IconButton.svelte";
  import Switch from "./Switch.svelte";

  interface Props {
    /** 무엇을 고르는 달력인지 (화면 읽기 프로그램에 알려 주는 이름). 예: "시작일 고르기" */
    label: string;
    /** 지금 골라져 있는 날짜. 없으면 빈 글자 */
    value: ISODate | "";
    today: ISODate;
    weekFirst: WeekFirst;
    /** 공휴일 이름을 돌려준다. 공휴일이 아니면 빈 글자 */
    holidayName: (date: ISODate) => string;
    /** 날짜를 골랐을 때. 「지우기」를 누르면 빈 글자가 온다 */
    onpick: (date: ISODate | "") => void;
    /** 함께 보여 줄 기간. 양 끝은 옅은 동그라미로, 사이 날짜는 옅은 띠로 칠한다 (시작일 · 마감일을 고를 때) */
    range?: { start: ISODate; due: ISODate };
    /** 「지우기」를 보여 줄지 */
    clearable?: boolean;
    inline?: boolean;
    /** 고를 수 있는 가장 이른 날짜 (이 날은 고를 수 있다). 없으면 빈 글자 */
    min?: ISODate | "";
    /**
     * 머리 줄에 「기간」 스위치를 둔다. range 는 지금 기간을 고르는 중인지(스위치가 켜져 있는지),
     * target 은 다음에 누르는 날짜가 들어갈 칸이다. 칸에 적는 날짜는 위의 range 에서 읽는다.
     */
    span?: { range: boolean; onchange: (range: boolean) => void; target: SpanTarget; ontarget: (target: SpanTarget) => void };
  }
  type SpanTarget = "start" | "due";
  let { label, value, today, weekFirst, holidayName, onpick, range, clearable = true, inline = false, min = "", span }: Props = $props();
  const tomorrow = $derived(addDays(today, 1));

  // 처음에는 골라 둔 날짜(없으면 오늘)가 든 달을 보여 준다. 그 뒤로는 화살표로만 바뀐다.
  // svelte-ignore state_referenced_locally
  let month = $state(monthStart(value || range?.start || today));

  const shown = $derived(toDate(month));
  // 이틀 이상인 기간만 띠를 칠한다
  const band = $derived(range && range.start !== range.due ? range : undefined);
  const days = $derived(monthWeeks(month, weekFirst).flatMap((ws) => Array.from({ length: 7 }, (_, i) => addDays(ws, i))));
  /** 시작일 · 마감일 칸. 마감일이 시작일과 같으면 아직 고르지 않은 것이다 (하루짜리는 스위치를 끈 상태다) */
  const ends = $derived<{ target: SpanTarget; name: string; date: ISODate | "" }[]>([
    { target: "start", name: "시작일", date: range?.start ?? "" },
    { target: "due", name: "마감일", date: band?.due ?? "" },
  ]);
</script>

<div class="picker" class:inline role="dialog" aria-label={label}>
  <!-- 화살표는 월 이름 양옆에 둔다. 「기간」 스위치가 있으면 오른쪽 끝에 두고, 없으면 월 이름을 가운데에 둔다 -->
  <div class="head" class:centered={!span}>
    <IconButton icon="chevronLeft" title="이전 달" size={33} iconSize={15} onclick={() => (month = addMonths(month, -1))} />
    <b>{shown.getFullYear()}년 {shown.getMonth() + 1}월</b>
    <IconButton icon="chevronRight" title="다음 달" size={33} iconSize={15} onclick={() => (month = addMonths(month, 1))} />
    {#if span}
      <!-- label 로 감싸서 글자를 눌러도 켜지고 꺼진다 -->
      <label class="span" class:on={span.range}>기간<Switch checked={span.range} label="기간으로 고르기" onchange={span.onchange} /></label>
    {/if}
  </div>

  {#if span?.range}
    <!-- 마감일 칸은 시작일을 고른 뒤에 누를 수 있다 -->
    <div class="ends">
      {#each ends as end (end.target)}
        <button type="button" class:on={span.target === end.target} aria-pressed={span.target === end.target} disabled={end.target === "due" && !range} onclick={() => span.ontarget(end.target)}>
          <span>{end.name}</span><b class:none={!end.date}>{end.date ? mdw(end.date) : "선택"}</b>
        </button>
      {/each}
    </div>
  {/if}

  <div class="grid">
    {#each weekdayOrder(weekFirst) as day (day)}
      <span class="weekday" class:sat={day === 6} class:sun={day === 0}>{WEEKDAYS[day]}</span>
    {/each}
    {#each days as d (d)}
      {@const holiday = holidayName(d)}
      <span class="cell" class:between={band && d > band.start && d < band.due} class:from={d === band?.start} class:to={d === band?.due}>
        <button
          type="button"
          class:out={d.slice(0, 7) !== month.slice(0, 7)}
          class:sat={weekday(d) === 6}
          class:sun={weekday(d) === 0 || holiday !== ""}
          class:today={d === today}
          class:end={d === range?.start || d === range?.due}
          class:selected={d === value}
          disabled={d < min}
          title={holiday || undefined}
          onclick={() => onpick(d)}
        >
          {toDate(d).getDate()}
        </button>
      </span>
    {/each}
  </div>

  <div class="foot">
    {#if today >= min}<button type="button" onclick={() => onpick(today)}><ChipPill hue={285}>오늘</ChipPill></button>{/if}
    {#if tomorrow >= min}<button type="button" onclick={() => onpick(tomorrow)}><ChipPill hue={285}>내일</ChipPill></button>{/if}
    {#if value && clearable}<button type="button" class="clear" onclick={() => onpick("")}><ChipPill>지우기</ChipPill></button>{/if}
  </div>
</div>

<style>
  .picker {
    position: absolute;
    top: calc(100% + 12px);
    left: 50%;
    z-index: 8;
    width: 300px;
    padding: 14px 14px 12px;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: var(--shadow-float);
    transform: translateX(-50%);
    animation: float-in 0.24s cubic-bezier(0.2, 0.9, 0.3, 1) both;
    color: var(--tx);
    cursor: default;
  }
  .inline {
    position: static;
    width: auto;
    margin: 4px 0 10px;
    padding: 12px 10px 10px;
    border-radius: 16px;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.06),
      0 10px 26px rgb(16 24 40 / 0.1);
    transform: none;
    animation-name: unfold;
  }
  @keyframes unfold {
    from {
      opacity: 0;
      transform: translateY(-6px);
    }
  }
  .head {
    display: flex;
    align-items: center;
    margin-bottom: 6px;
  }
  .centered {
    justify-content: center;
  }
  /*
    머리 줄은 33px(홀수)다. 월 이름 · 「기간」 글자 · 스위치 · 화살표의 세로 가운데가 한 줄에 맞는다 (ChipPill 의 설명 참고).
    15px 글자는 줄 높이만으로는 0.5px 위에 놓여서 위 여백 1px 로 내린다.
    월 이름의 너비는 가장 긴 「2026년 12월」에 맞춰 고정한다. 달을 넘겨도 오른쪽 화살표가 제자리에 있어야 이어서 누를 수 있다.
  */
  .head b {
    flex: none;
    width: 90px;
    padding-top: 1px;
    font-size: 15px;
    line-height: 32px;
    text-align: center;
  }
  /* 「기간」 스위치: 켜면 글자와 스위치가 보라색이 된다 (스위치의 기본 켜짐 색은 설정 화면의 초록) */
  .span {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0 4px 0 auto;
    font-size: 12.5px;
    line-height: 17px;
    color: var(--tx-2);
    white-space: nowrap;
    cursor: pointer;
  }
  .span.on {
    font-weight: 600;
    color: var(--ac);
  }
  .span :global(.switch) {
    width: 35px;
    height: 21px;
  }
  .span :global(.switch::after) {
    width: 17px;
    height: 17px;
  }
  .span :global(.switch:checked) {
    background: var(--ac);
  }
  /* 켜짐 손잡이는 Switch 처럼 transform 으로 옮긴다 (35px 바탕 - 17px 손잡이 - 양옆 2px = 14px) */
  .span :global(.switch:checked::after) {
    transform: translateX(14px);
  }
  /*
    시작일 · 마감일 칸. 입력 칸 두 개처럼 나란히 두고, 다음에 누르는 날짜가 들어갈 칸에만 보라 테두리를 친다.
    높이가 홀수인 것은 12.5px 글자를 세로 정가운데에 두기 위해서다 (ChipPill 의 설명 참고).
  */
  .ends {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
    margin: 0 2px 6px;
  }
  .ends button {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    height: 33px;
    padding: 0 9px;
    border-radius: 9px;
    background: var(--fill);
    font-size: 12.5px;
    line-height: 17px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .ends button:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .ends b {
    color: var(--tx);
    font-weight: 600;
  }
  .ends .none {
    color: var(--tx-3);
    font-weight: 400;
  }
  .ends .on {
    background: var(--ac-soft);
    box-shadow: inset 0 0 0 1.5px var(--ac);
    color: var(--ac);
  }
  .ends .on .none {
    color: var(--ac);
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    row-gap: 2px;
    justify-items: center;
  }
  /* 날짜 한 칸. 기간의 띠는 칸 전체 폭으로 칠해야 옆 칸과 끊기지 않고 이어진다 */
  .cell {
    justify-self: stretch;
    display: grid;
    place-items: center;
  }
  .between {
    background: var(--ac-soft);
  }
  .from {
    background: linear-gradient(90deg, transparent 50%, var(--ac-soft) 50%);
  }
  .to {
    background: linear-gradient(90deg, var(--ac-soft) 50%, transparent 50%);
  }
  /* 요일 머리글. 날짜 칸(.cell)도 span 이라 .grid span 으로 쓰면 칸까지 28px 로 줄어 36px 동그라미가 위아래 줄과 겹친다 */
  .weekday {
    height: 28px;
    font-size: 12px;
    line-height: 28px;
    color: var(--tx-3);
  }
  /*
    칸이 좁으면(오른쪽 칸) 너비가 36px 보다 줄어든다. 높이도 너비를 따라야 동그라미가 타원이 되지 않는다.
    줄어든 너비는 정수로 내린다. 34.14px 같은 소수 크기가 되면 숫자가 동그라미의 가운데보다 1px 위에 놓인다.
  */
  .grid button {
    width: min(36px, round(down, 100%, 1px));
    aspect-ratio: 1;
    border-radius: 50%;
    font-size: 13.5px;
    /* 동그라미 가운데에 두는 숫자라 제 폭 숫자로 쓴다. 표 맞춤 숫자는 「1」의 왼쪽이 비어 11 · 13 · 14일 등이 1px 밀린다 */
    font-variant-numeric: proportional-nums;
  }
  /* 고른 날은 올려도 고른 모양 그대로 둔다 (.selected:hover) */
  .grid button:hover:not(:disabled, .selected) {
    background: var(--fill);
  }
  .grid button:disabled {
    opacity: 0.25;
    cursor: default;
  }
  .grid .sat {
    color: var(--sat);
  }
  .grid .sun {
    color: var(--sun);
  }
  .grid .out {
    opacity: 0.35;
  }
  .grid .today {
    box-shadow: inset 0 0 0 1.5px var(--ac);
    font-weight: 700;
  }
  .grid .end {
    background: var(--ac-soft);
    color: var(--ac);
    font-weight: 700;
  }
  .grid .selected,
  .grid .selected:hover {
    background: var(--ac);
    color: #fff;
    font-weight: 700;
    box-shadow: none;
  }
  .foot {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--line);
    white-space: nowrap;
  }
  .foot .clear {
    margin-left: auto;
  }
  .foot :global(.chip) {
    height: 27px;
    padding: 0 12px;
  }
  .foot button:hover :global(.chip) {
    filter: brightness(0.96);
  }
</style>
