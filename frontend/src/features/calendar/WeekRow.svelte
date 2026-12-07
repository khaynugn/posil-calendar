<!-- 달력의 한 주: 날짜 칸 7개와 그 위에 얹는 막대들 -->
<script lang="ts">
  import type { Task } from "$lib/api";
  import { addDays, toDate, weekday, type ISODate } from "$lib/core/dates";
  import { isPlanned, itemKey } from "$lib/core/repeat";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import TaskBar from "./TaskBar.svelte";
  import type { WeekModel } from "./weekModel";

  interface Props {
    week: WeekModel<Task>;
    /** 보고 있는 달 (그 달의 1일) */
    month: ISODate;
    /** 달 경계 그림자에서 올라와 보일 달 (그 달의 1일). 스크롤이 멈춘 뒤에야 month 를 따라간다. */
    raised: ISODate;
    today: ISODate;
  }
  let { week, month, raised, today }: Props = $props();

  const inMonth = (d: ISODate) => d.slice(0, 7) === month.slice(0, 7);
  // 달이 시작하는 날은 "1월 1일" 처럼 달까지 적는다.
  const dayLabel = (d: ISODate) => {
    const date = toDate(d);
    return date.getDate() === 1 ? `${date.getMonth() + 1}월 1일` : String(date.getDate());
  };
  // 달 경계 그림자: raised 달을 기준으로 한 달 걸러 올라오고 내려앉는다.
  // 내려앉은 달(sunk) 칸 안쪽의 달 경계 쪽 가장자리에만 그림자가 보인다.
  const sunk = (d: ISODate) => (Number(d.slice(5, 7)) - Number(raised.slice(5, 7))) % 2 !== 0;
  // n 칸 떨어진 날이 다른 달이면 그쪽이 경계다 (위 -7, 아래 +7, 왼쪽 -1, 오른쪽 +1).
  const crosses = (d: ISODate, n: number) => addDays(d, n).slice(5, 7) !== d.slice(5, 7);
  /** 끌고 있는 업무를 지금 놓으면 이 날짜에 걸치는지 */
  const isDropTarget = (d: ISODate) => drag.target !== null && d >= drag.target.start && d <= drag.target.due;
</script>

<!-- data-ws 는 MonthGrid 가 "이 좌표가 어느 날짜인지" 계산할 때 읽는다 -->
<div class="week" data-ws={week.ws}>
  <div class="days">
    {#each week.days as day, i (day.date)}
      {@const holiday = data.holidayName(day.date)}
      <button
        type="button"
        class="day"
        class:first={day.date.endsWith("-01")}
        class:sunk={sunk(day.date)}
        class:edge-top={crosses(day.date, -7)}
        class:edge-bottom={crosses(day.date, 7)}
        class:edge-left={i > 0 && crosses(day.date, -1)}
        class:edge-right={i < 6 && crosses(day.date, 1)}
        class:out={!inMonth(day.date)}
        class:today={day.date === today}
        class:selected={day.date === ui.day}
        class:drop={isDropTarget(day.date)}
        class:sat={weekday(day.date) === 6}
        class:sun={weekday(day.date) === 0 || holiday !== ""}
        aria-pressed={day.date === ui.day}
        onclick={() => ui.toggleDay(day.date)}
        ondblclick={() => actions.createAt(day.date)}
      >
        <span class="num"><span class="digits">{dayLabel(day.date)}</span></span>
        {#if holiday}<span class="holiday" title={holiday}>{holiday}</span>{/if}
        {#if day.hidden}<span class="more">+{day.hidden}개</span>{/if}
      </button>
    {/each}
  </div>

  <div class="bars">
    {#each week.connectors as c (itemKey(c.item))}
      {@const hue = data.hueOf(c.item)}
      <i
        class="connector"
        class:plain={hue === undefined}
        class:planned={isPlanned(c.item)}
        class:flat-left={c.flatLeft}
        class:flat-right={c.flatRight}
        style:grid-column="{c.col + 1} / span {c.span}"
        style:grid-row={c.lane + 1}
        style:--h={hue}
      ></i>
    {/each}
    {#each week.pieces as piece (`${itemKey(piece.item)}:${piece.col}`)}
      <TaskBar {piece} ws={week.ws} />
    {/each}
  </div>
</div>

<style>
  .week {
    position: relative;
    flex: none;
    height: var(--week-h);
    border-top: 1px solid var(--line);
  }
  .days {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
  }
  .day {
    position: relative;
    /* 버튼은 내용을 가운데에 두므로, 날짜 숫자가 칸의 왼쪽 위에 오게 한다 */
    display: flex;
    /* 숫자와 공휴일 이름을 같은 글줄에 놓는다. 따로 가운데를 맞추면 글자 크기가 달라 1px 씩 어긋난다 */
    align-items: baseline;
    gap: 2px;
    /*
      숫자는 왼쪽 위에 놓고 공휴일 이름은 그 옆에 붙인다. "+N개" 는 칸 맨 아래에 따로 둔다.
      글자에서 칸 가장자리까지의 여백이 왼쪽 · 위쪽 · 오른쪽 모두 같게(화면에서 재면 13px) 맞춘 값이다:
      숫자 왼쪽(여백 7 + 숫자 동그라미 안쪽 5), 위쪽(여백 7 + 동그라미 안에서 글자 위 6), 오른쪽(여백 12). 나머지 1px 는 글자 자체의 빈 테두리다.
      오른쪽 여백은 긴 공휴일 이름이 "…" 까지 포함해 넘지 않는 한도다.
      달력이 가장 좁을 때(770px)에도 "24 부처님오신날" 이 다 보이는 값이라, 바꾸면 그 너비에서 다시 재야 한다.
    */
    padding: 7px 12px 8px 7px;
    border-right: 1px solid var(--line-soft);
    cursor: pointer;
  }
  .day:last-child {
    border-right: 0;
  }
  .day:hover {
    background: var(--hover);
  }
  /* 보고 있는 달 밖의 칸은 바탕을 아주 살짝 어둡게 해서 달을 구분한다 (막대는 그림자가 있어 그대로 보인다) */
  .day.out {
    background: oklch(0.978 0.003 285);
  }
  /* 고른 칸 · 놓을 칸 표시가 마우스 색에 가려지지 않게 뺀다 */
  .day.out:hover:not(.selected, .drop) {
    background: oklch(0.968 0.004 285);
  }
  .day.selected {
    background: var(--ac-soft);
  }
  .day.drop {
    background: var(--ac-drop);
  }
  .num {
    display: inline-grid;
    /* 숫자는 동그라미의 왼쪽 안쪽 여백에 붙인다. 가운데에 두면 한 자리 숫자만 왼쪽 여백이 넓어진다 */
    place-items: center start;
    min-width: 22px;
    height: 22px;
    padding: 0 5px;
    border-radius: 11px;
    font-size: 13px;
    font-weight: 500;
    color: var(--tx-2);
  }
  /*
    글줄 위아래의 빈 공간을 잘라 숫자 획(대문자 높이에서 기준선까지)만 남긴다. 그래야 동그라미 위아래 가운데에 온다 (자르지 않으면 2px 위로 뜬다).
    text-box 는 grid 상자에는 듣지 않아서 안쪽 span(grid 칸)에 준다.
  */
  .digits {
    text-box: trim-both cap alphabetic;
  }
  .sat .num {
    color: var(--sat);
  }
  .sun .num,
  .holiday {
    color: var(--sun);
  }
  .out .num,
  .out .holiday {
    opacity: 0.4;
  }
  .selected .num {
    color: var(--ac);
    font-weight: 700;
  }
  /*
    달 경계. 선을 긋지 않고, 내려앉은 달 칸의 안쪽 가장자리 가운데 다른 달과 닿는 쪽에 옅은 그림자를 번지게 한다.
    한쪽 달에만 그리면 달마다 한 층씩 계속 내려가 보여서(2026-12-03), 보고 있는 달을 기준으로 번갈아 하게 했다.
    여러 쪽 그림자를 한 칸에서 함께 그려야 1일 · 말일 칸 모서리에서 자연스럽게 만난다.
    경계 쪽 그림자는 늘 그려 두고 색만 바꾼다. 그래야 보고 있는 달이 바뀔 때 그림자가 툭 바뀌지 않고 서서히 옮겨 간다.
  */
  .day {
    --edge-c: transparent;
    box-shadow:
      var(--edge-t, inset 0 0 transparent),
      var(--edge-b, inset 0 0 transparent),
      var(--edge-l, inset 0 0 transparent),
      var(--edge-r, inset 0 0 transparent);
    transition: box-shadow 0.3s;
  }
  .sunk {
    --edge-c: var(--month-edge);
  }
  .edge-top {
    --edge-t: inset 0 10px 10px -10px var(--edge-c);
  }
  .edge-bottom {
    --edge-b: inset 0 -10px 10px -10px var(--edge-c);
  }
  .edge-left {
    --edge-l: inset 10px 0 10px -10px var(--edge-c);
  }
  .edge-right {
    --edge-r: inset -10px 0 10px -10px var(--edge-c);
  }
  /* 달이 시작하는 날: "12월 1일" 을 보라색으로 */
  .first .num {
    color: var(--ac);
    font-weight: 700;
  }
  /* 오늘은 동그라미가 보이므로 이름이 동그라미에 붙지 않게 띄운다 */
  .today .holiday {
    margin-left: 3px;
  }
  .today .num {
    /* 오늘은 동그라미가 보이므로 숫자를 그 가운데에 둔다 */
    justify-items: center;
    background: var(--ac);
    color: #fff;
    font-weight: 700;
    opacity: 1;
  }
  /* 공휴일 이름은 줄을 바꾸지 않는다 (둘째 줄은 막대 자리와 겹친다). 칸에 다 안 들어가는 긴 이름은 끝을 줄인다 */
  .holiday {
    min-width: 0;
    overflow: hidden;
    font-size: 12px;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  /* 줄이 모자라 그리지 못한 건수: 칸 맨 아래, 막대 왼쪽 끝 선에 맞춘 작은 알약. 이 줄 자리는 fitWeek 가 비워 둔다 */
  .more {
    position: absolute;
    left: 5px;
    bottom: 4px;
    height: 18px;
    padding: 0 8px;
    border-radius: 9px;
    background: var(--fill-strong);
    font-size: 12px;
    font-weight: 600;
    line-height: 18px;
    color: var(--tx-2);
  }

  /* 막대 층은 날짜 칸을 덮고 있다. 막대가 없는 빈 자리를 누르면 아래 날짜 칸이 눌리게 한다 */
  .bars {
    position: absolute;
    left: 0;
    right: 0;
    top: var(--bars-top);
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    grid-auto-rows: var(--bar-h);
    row-gap: var(--bar-gap);
    pointer-events: none;
  }
  .bars > :global(*) {
    pointer-events: auto;
  }
  /* 쉬는 날을 건너뛴 자리를 잇는 점선 (6px 칠하고 4px 비움) */
  .bars > .connector {
    --line: oklch(0.89 0.065 var(--h, 285));
    pointer-events: none;
    align-self: center;
    height: 2px;
    margin: 0 5px;
    background: repeating-linear-gradient(90deg, var(--line) 0 6px, transparent 6px 10px);
  }
  .connector.plain {
    --line: var(--plain-line);
  }
  /* 반복의 예정 건은 막대(TaskBar .planned)와 같이 흐리게 */
  .connector.planned {
    opacity: 0.45;
  }
  .connector.flat-left {
    margin-left: 0;
  }
  .connector.flat-right {
    margin-right: 0;
  }
</style>
