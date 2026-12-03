<!--
  시작 시각 하나를 고른다. 왼쪽 「시」 열(0~23시)과 오른쪽 「분」 열(5분 단위)이 따로 스크롤된다.
  시와 분을 둘 다 눌러야 정해진다 (onpick). 순서는 상관없고, 먼저 누른 쪽은 고른 표시만 한다.
  이미 시각이 있으면 그 시 · 분이 미리 표시되지만, 누른 것으로 치지 않는다 (분만 눌러 바로 닫히면 시를 바꿀 수 없다).
  처음 펼치면 고른 시각(없으면 9시 · 0분)이 열 가운데쯤 보이게 스크롤한다.
  기본은 버튼 바로 아래에 뜨는 모양이라 부모는 position: relative 인 자리에 넣는다.
  inline 이면 떠 있지 않고 놓인 자리에 펼쳐진다 (스크롤되는 좁은 칸 · 빠른 입력 창 안).
  min 을 주면 그보다 이른 시 · 분은 누를 수 없다 (하루짜리 업무의 종료 시각).
-->
<script lang="ts">
  import ChipPill from "./ChipPill.svelte";

  interface Props {
    /** 지금 골라져 있는 시각 "HH:MM". 없으면 빈 글자 */
    value: string;
    /** 시각을 정했을 때. 「지우기」를 누르면 빈 글자가 온다 */
    onpick: (time: string) => void;
    inline?: boolean;
    /** 고를 수 있는 가장 이른 시각 "HH:MM" (이 시각은 고를 수 있다). 없으면 빈 글자 */
    min?: string;
  }
  let { value, onpick, inline = false, min = "" }: Props = $props();

  const pad = (n: number) => String(n).padStart(2, "0");
  const HOURS = Array.from({ length: 24 }, (_, i) => pad(i));
  const MINUTES = Array.from({ length: 12 }, (_, i) => pad(i * 5));

  // 고른 시 · 분. 둘 다 누르기 전까지 여기에만 둔다.
  // 처음 값만 쓰면 된다: 이 부품은 펼칠 때마다 새로 만들어진다.
  // svelte-ignore state_referenced_locally
  let hour = $state(value.slice(0, 2));
  // svelte-ignore state_referenced_locally
  let minute = $state(value.slice(3, 5));
  // 이번에 펼친 뒤 직접 누른 쪽
  let hourPicked = $state(false);
  let minutePicked = false;

  function commit() {
    if (!hourPicked || !minutePicked) return;
    // 분을 먼저 누르고 시를 골랐는데 합친 시각이 min 보다 이르면 정하지 않고 분만 다시 고르게 한다.
    if (`${hour}:${minute}` < min) {
      minute = "";
      minutePicked = false;
      return;
    }
    onpick(`${hour}:${minute}`);
  }
  function pickHour(h: string) {
    hour = h;
    hourPicked = true;
    commit();
  }
  function pickMinute(m: string) {
    minute = m;
    minutePicked = true;
    commit();
  }

  /** 처음 펼칠 때 고른 칸(없으면 기본 칸)이 열 가운데쯤 보이게 한다. */
  function reveal(list: HTMLElement, fallback: string) {
    const target = list.querySelector<HTMLElement>(".selected") ?? list.querySelector<HTMLElement>(`[data-v="${fallback}"]`);
    if (target) list.scrollTop = target.offsetTop - (list.clientHeight - target.offsetHeight) / 2;
  }
</script>

<div class="time-picker" class:inline role="dialog" aria-label="시간 고르기">
  <div class="cols">
    <div class="col">
      <div class="label">시</div>
      <div class="slots" use:reveal={min ? min.slice(0, 2) : "09"}>
        {#each HOURS as h (h)}
          <!-- "HH:MM" 은 글자 순서가 시각 순서와 같다. 그 시의 마지막 칸(55분)도 min 보다 이르면 그 시 전체를 막는다 -->
          <button type="button" data-v={h} class:selected={h === hour} disabled={`${h}:55` < min} aria-pressed={h === hour} onclick={() => pickHour(h)}>{h}</button>
        {/each}
      </div>
    </div>
    <div class="col">
      <div class="label">분</div>
      <div class="slots" use:reveal={"00"}>
        {#each MINUTES as m (m)}
          <!-- 미리 표시된 시는 아직 고른 것이 아니라서, 시를 누른 뒤에만 그 시 기준으로 이른 분을 막는다 -->
          <button type="button" data-v={m} class:selected={m === minute} disabled={hourPicked && `${hour}:${m}` < min} aria-pressed={m === minute} onclick={() => pickMinute(m)}>{m}</button>
        {/each}
      </div>
    </div>
  </div>
  {#if value}
    <div class="foot">
      <button type="button" onclick={() => onpick("")}><ChipPill>지우기</ChipPill></button>
    </div>
  {/if}
</div>

<style>
  /* 떠 있는 카드 모양은 DatePicker 와 같다. 너비는 숫자 두 열이 들어갈 만큼만 쓴다 */
  .time-picker {
    position: absolute;
    top: calc(100% + 12px);
    left: 50%;
    z-index: 8;
    width: max-content;
    padding: 8px;
    border-radius: 16px;
    background: var(--surface);
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.06),
      0 18px 44px rgb(16 24 40 / 0.18);
    transform: translateX(-50%);
    color: var(--tx);
    cursor: default;
  }
  .inline {
    position: static;
    margin: 4px 0 10px;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.06),
      0 10px 26px rgb(16 24 40 / 0.1);
    transform: none;
  }
  .cols {
    display: grid;
    grid-template-columns: 52px 52px;
    gap: 4px;
  }
  .label {
    margin-bottom: 2px;
    font-size: 11.5px;
    font-weight: 600;
    text-align: center;
    color: var(--tx-3);
  }
  /*
    다섯 칸 높이만 보이고 나머지는 휠로 스크롤한다. 가운데 맞추기 계산(offsetTop)의 기준이 되도록 relative 로 둔다.
    좁은 열에 Windows 스크롤 막대(위아래 화살표 포함)가 붙으면 숫자보다 눈에 띄어서 숨긴다. 위아래가 잘린 칸이 더 있다는 표시다.
  */
  .slots {
    position: relative;
    display: grid;
    gap: 2px;
    max-height: calc(5 * 28px + 4 * 2px);
    overflow-y: auto;
    scrollbar-width: none;
  }
  .slots button {
    height: 28px;
    border-radius: 8px;
    font-size: 13.5px;
    font-variant-numeric: tabular-nums;
  }
  /* 고른 칸은 올려도 고른 모양(보라 바탕 · 흰 글자) 그대로 둔다. 옅은 바탕이 덮으면 흰 글자가 안 보인다 */
  .slots button:hover:not(:disabled, .selected) {
    background: var(--fill);
  }
  .slots button:disabled {
    color: var(--tx-3);
    opacity: 0.5;
    cursor: default;
  }
  .slots .selected,
  .slots .selected:hover {
    background: var(--ring);
    color: #fff;
    font-weight: 700;
  }
  .foot {
    display: flex;
    justify-content: center;
    margin-top: 6px;
    padding-top: 6px;
    border-top: 1px solid var(--line);
  }
  .foot :global(.chip) {
    height: 24px;
    padding: 0 10px;
  }
</style>
