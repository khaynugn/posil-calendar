<!--
  시작 시각 하나를 고른다. 30분 단위 칸이 줄지어 있고, 처음 펼치면 고른 시각(없으면 09:00)이 보이게 스크롤한다.
  기본은 버튼 바로 아래에 뜨는 모양이라 부모는 position: relative 인 자리에 넣는다.
  inline 이면 떠 있지 않고 놓인 자리에 펼쳐진다 (스크롤되는 좁은 칸 · 빠른 입력 창 안).
-->
<script lang="ts">
  import ChipPill from "./ChipPill.svelte";

  interface Props {
    /** 지금 골라져 있는 시각 "HH:MM". 없으면 빈 글자 */
    value: string;
    /** 시각을 골랐을 때. 「지우기」를 누르면 빈 글자가 온다 */
    onpick: (time: string) => void;
    inline?: boolean;
  }
  let { value, onpick, inline = false }: Props = $props();

  // ponytail: 30분 단위만 고른다. 15분 · 10분 단위가 필요해지면 칸을 늘리거나 직접 적는 칸을 더한다.
  const SLOTS = Array.from({ length: 48 }, (_, i) => `${String(Math.floor(i / 2)).padStart(2, "0")}:${i % 2 ? "30" : "00"}`);

  /** 처음 펼칠 때 고른 시각(없으면 09:00)이 목록 가운데쯤 보이게 한다. */
  function reveal(list: HTMLElement) {
    const target = list.querySelector<HTMLElement>(`[data-time="${value || "09:00"}"]`);
    if (target) list.scrollTop = target.offsetTop - (list.clientHeight - target.offsetHeight) / 2;
  }
</script>

<div class="picker" class:inline role="dialog" aria-label="시간 고르기">
  <div class="slots" use:reveal>
    {#each SLOTS as time (time)}
      <button type="button" data-time={time} class:selected={time === value} onclick={() => onpick(time)}>{time}</button>
    {/each}
  </div>
  {#if value}
    <div class="foot">
      <button type="button" onclick={() => onpick("")}><ChipPill>지우기</ChipPill></button>
    </div>
  {/if}
</div>

<style>
  /* 떠 있는 카드 모양은 DatePicker 와 같다 */
  .picker {
    position: absolute;
    top: calc(100% + 12px);
    left: 50%;
    z-index: 8;
    width: 300px;
    padding: 12px;
    border-radius: 20px;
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
    width: auto;
    margin: 4px 0 10px;
    padding: 10px;
    border-radius: 16px;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.06),
      0 10px 26px rgb(16 24 40 / 0.1);
    transform: none;
  }
  /* 네 칸씩 줄지어 여섯 줄 높이만 보이고 나머지는 스크롤한다. 가운데 맞추기 계산(offsetTop)의 기준이 되도록 relative 로 둔다 */
  .slots {
    position: relative;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 4px;
    max-height: calc(6 * 34px + 5 * 4px);
    overflow-y: auto;
  }
  .slots button {
    height: 34px;
    border-radius: 10px;
    font-size: 13.5px;
    font-variant-numeric: tabular-nums;
  }
  .slots button:hover {
    background: var(--fill);
  }
  .slots .selected,
  .slots .selected:hover {
    background: var(--ring);
    color: #fff;
    font-weight: 700;
  }
  .foot {
    display: flex;
    justify-content: flex-end;
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--line);
  }
  .foot :global(.chip) {
    height: 28px;
    padding: 0 12px;
  }
</style>
