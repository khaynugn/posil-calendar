<!--
  시작 시각 하나를 고른다. 왼쪽 「시」 열(0~23시)과 오른쪽 「분」 열(5분 단위)이 따로 스크롤된다.
  시를 누르면 고른 표시만 하고, 분을 누르면 그 시 · 분으로 정해진다 (onpick). 시를 고르기 전에는 분을 누를 수 없다.
  처음 펼치면 고른 시각(없으면 9시 · 0분)이 열 가운데쯤 보이게 스크롤한다.
  기본은 버튼 바로 아래에 뜨는 모양이라 부모는 position: relative 인 자리에 넣는다.
  inline 이면 떠 있지 않고 놓인 자리에 펼쳐진다 (스크롤되는 좁은 칸 · 빠른 입력 창 안).
-->
<script lang="ts">
  import ChipPill from "./ChipPill.svelte";

  interface Props {
    /** 지금 골라져 있는 시각 "HH:MM". 없으면 빈 글자 */
    value: string;
    /** 시각을 정했을 때. 「지우기」를 누르면 빈 글자가 온다 */
    onpick: (time: string) => void;
    inline?: boolean;
  }
  let { value, onpick, inline = false }: Props = $props();

  const pad = (n: number) => String(n).padStart(2, "0");
  const HOURS = Array.from({ length: 24 }, (_, i) => pad(i));
  const MINUTES = Array.from({ length: 12 }, (_, i) => pad(i * 5));

  // 고른 시각을 시 · 분으로 나눈다. 시는 분을 누르기 전까지 여기에만 둔다.
  // 처음 값만 쓰면 된다: 이 부품은 펼칠 때마다 새로 만들어진다.
  // svelte-ignore state_referenced_locally
  let hour = $state(value.slice(0, 2));
  const minute = $derived(value.slice(3, 5));

  /** 처음 펼칠 때 고른 칸(없으면 기본 칸)이 열 가운데쯤 보이게 한다. */
  function reveal(list: HTMLElement, fallback: string) {
    const target = list.querySelector<HTMLElement>(".selected") ?? list.querySelector<HTMLElement>(`[data-v="${fallback}"]`);
    if (target) list.scrollTop = target.offsetTop - (list.clientHeight - target.offsetHeight) / 2;
  }
</script>

<div class="picker" class:inline role="dialog" aria-label="시간 고르기">
  <div class="cols">
    <div class="col">
      <div class="label">시</div>
      <div class="slots" use:reveal={"09"}>
        {#each HOURS as h (h)}
          <button type="button" data-v={h} class:selected={h === hour} aria-pressed={h === hour} onclick={() => (hour = h)}>{h}</button>
        {/each}
      </div>
    </div>
    <div class="col">
      <div class="label">분</div>
      <div class="slots" use:reveal={"00"}>
        {#each MINUTES as m (m)}
          {@const selected = hour !== "" && hour === value.slice(0, 2) && m === minute}
          <button type="button" data-v={m} class:selected disabled={!hour} aria-pressed={selected} onclick={() => onpick(`${hour}:${m}`)}>{m}</button>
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
  /* 떠 있는 카드 모양은 DatePicker 와 같다 */
  .picker {
    position: absolute;
    top: calc(100% + 12px);
    left: 50%;
    z-index: 8;
    width: 220px;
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
  .cols {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .label {
    margin-bottom: 4px;
    font-size: 12px;
    font-weight: 600;
    text-align: center;
    color: var(--tx-3);
  }
  /*
    여섯 칸 높이만 보이고 나머지는 휠로 스크롤한다. 가운데 맞추기 계산(offsetTop)의 기준이 되도록 relative 로 둔다.
    좁은 열에 Windows 스크롤 막대(위아래 화살표 포함)가 붙으면 숫자보다 눈에 띄어서 숨긴다. 위아래가 잘린 칸이 더 있다는 표시다.
  */
  .slots {
    position: relative;
    display: grid;
    gap: 2px;
    max-height: calc(6 * 32px + 5 * 2px);
    overflow-y: auto;
    scrollbar-width: none;
  }
  .slots button {
    height: 32px;
    border-radius: 9px;
    font-size: 14px;
    font-variant-numeric: tabular-nums;
  }
  .slots button:hover:not(:disabled) {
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
