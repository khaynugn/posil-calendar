<!--
  시각을 고르는 시간 목록. 30분 단위로 늘어놓고, 그 밖의 시각은 위 칸에 숫자로 적는다 (1410 · 14:10 · 14).
  기본은 칸 하나(시각 하나)다. end 를 주면 시작 · 종료 두 칸을 나란히 둔다 (빠른 입력):
  시작을 눌러도 닫히지 않아 종료를 이어서 고를 수 있고, 종료를 누르면 닫힌다 (onclose).
  min 을 주면 그보다 늦은 칸만 늘어놓고 칸마다 min 부터의 길이를 적는다 (하루짜리 업무의 종료 시각). 직접 적을 때는 min 과 같은 시각까지 받는다.
  처음 펼치면 고른 시각(없으면 9시)이 목록 가운데쯤 보이게 스크롤한다.
  기본은 버튼 바로 아래에 뜨는 모양이라 부모는 position: relative 인 자리에 넣는다.
  inline 이면 떠 있지 않고 놓인 자리에 펼쳐진다 (빠른 입력 창 안).
-->
<script lang="ts">
  import { tick } from "svelte";
  import { durationLabel, readTime, slotOf, timeSlots, toMinutes } from "$lib/core/tasks";
  import ChipPill from "./ChipPill.svelte";

  interface EndColumn {
    /** 지금 골라져 있는 종료 시각 "HH:MM". 없으면 빈 글자 */
    value: string;
    /** 시작과 같은 날에 끝나는지 (하루짜리 업무). 그러면 시작 시각보다 늦은 칸만 늘어놓고 칸마다 길이를 적는다 */
    sameDay: boolean;
    /** 종료 시각을 정했을 때. 「종료 없음」이면 빈 글자가 온다 */
    onpick: (time: string) => void;
  }
  interface Props {
    /** 지금 골라져 있는 시각 "HH:MM". 없으면 빈 글자 */
    value: string;
    /** 시각을 정했을 때. 「지우기」를 누르면 빈 글자가 온다 */
    onpick: (time: string) => void;
    inline?: boolean;
    /** 이보다 늦은 칸만 늘어놓는다. 없으면 빈 글자 */
    min?: string;
    /** 종료 시각 칸을 옆에 함께 둔다 */
    end?: EndColumn;
    /** 다 골랐을 때: 마지막 칸의 시각을 누르거나 「지우기」를 누른 뒤 */
    onclose?: () => void;
  }
  let { value, onpick, inline = false, min = "", end, onclose }: Props = $props();

  interface Column {
    key: "start" | "end";
    /** 칸 머리글. 칸이 하나면 없다 */
    label: string;
    value: string;
    min: string;
    placeholder: string;
    /** 맨 위에 「종료 없음」 줄을 두는지. 이 칸은 글 칸을 비워도 된다 */
    optional: boolean;
    /** 넓은 칸인지. 칸마다 길이(1.5시간)를 적는 칸과, 그 옆에 같은 너비로 맞춘 칸이다 */
    wide: boolean;
    pick: (time: string) => void;
    /** 고르면 닫는 마지막 칸인지 */
    last: boolean;
  }
  const columns = $derived<Column[]>(
    end
      ? [
          // 두 칸은 늘 같은 너비다. 넓이는 시작 시각을 고르기 전부터 정해 둔다 (고른 뒤에 넓어지면 열려 있는 목록의 너비가 바뀐다)
          { key: "start", label: "시작", value, min: "", placeholder: "09:00", optional: false, wide: end.sameDay, pick: onpick, last: false },
          { key: "end", label: "종료", value: end.value, min: end.sameDay ? value : "", placeholder: "없음", optional: true, wide: end.sameDay, pick: end.onpick, last: true },
        ]
      : [{ key: "start", label: "", value, min, placeholder: "직접 입력", optional: false, wide: min !== "", pick: onpick, last: true }],
  );

  function choose(col: Column, time: string) {
    col.pick(time);
    if (col.last) onclose?.();
  }

  function clear() {
    onpick("");
    onclose?.();
  }

  /**
   * 글 칸에 적은 시각을 받아들인다 (칸을 벗어나거나 Enter 를 누를 때).
   * 읽을 수 없거나 min 보다 이르면 원래 값으로 되돌리고 false 를 돌려준다.
   */
  function commit(col: Column, input: HTMLInputElement): boolean {
    const time = input.value.trim() === "" ? "" : readTime(input.value);
    if (time === null || (time === "" ? !col.optional : time < col.min)) {
      input.value = col.value;
      return false;
    }
    input.value = time;
    if (time !== col.value) col.pick(time);
    return true;
  }

  /** Enter: 적은 시각을 받아들이고, 다음 칸이 있으면 그 칸으로 가고 마지막 칸이면 닫는다. 받아들이지 못한 값이면 그대로 둔다. */
  async function onkeydown(e: KeyboardEvent & { currentTarget: HTMLInputElement }, col: Column) {
    if (e.key !== "Enter" || e.isComposing) return;
    const input = e.currentTarget;
    if (!commit(col, input)) return;
    if (col.last) return onclose?.();
    // 시작 시각이 정해져야 종료 칸이 열린다
    await tick();
    input.closest(".cols")?.querySelector<HTMLInputElement>(".col:last-child input:enabled")?.focus();
  }

  /** 처음 펼칠 때 target 칸이 목록 가운데쯤 보이게 한다. 그런 칸이 없으면 맨 위 그대로 둔다. */
  function reveal(list: HTMLElement, target: string) {
    const row = list.querySelector<HTMLElement>(`[data-v="${target}"]`);
    if (row) list.scrollTop = row.offsetTop - (list.clientHeight - row.offsetHeight) / 2;
  }
</script>

<div class="time-picker" class:inline role="dialog" aria-label="시간 고르기">
  <div class="cols">
    {#each columns as col (col.key)}
      <!-- 종료 칸은 시작 시각이 있어야 고를 수 있다 -->
      {@const locked = col.key === "end" && value === ""}
      <div class="col" class:wide={col.wide}>
        {#if col.label}<div class="label">{col.label}</div>{/if}
        <input
          value={col.value}
          placeholder={col.placeholder}
          disabled={locked}
          inputmode="numeric"
          maxlength="5"
          autocomplete="off"
          aria-label={`${col.label || "시각"} 직접 입력`}
          onchange={(e) => commit(col, e.currentTarget)}
          onkeydown={(e) => onkeydown(e, col)}
        />
        {#if locked}
          <p class="empty">시작 시각을<br />먼저 고르세요</p>
        {:else}
          <!-- 기준 시각이 바뀌면 목록을 새로 만들어 처음 자리부터 보여 준다 -->
          {#key col.min}
            <div class="slots" use:reveal={col.value ? slotOf(col.value) : col.optional || col.min ? "" : "09:00"}>
              {#if col.optional}
                <button type="button" class="none" class:selected={col.value === ""} aria-pressed={col.value === ""} onclick={() => choose(col, "")}>종료 없음</button>
              {/if}
              {#each timeSlots(col.min) as t (t)}
                <button type="button" data-v={t} class:selected={t === col.value} aria-pressed={t === col.value} onclick={() => choose(col, t)}>
                  {t}{#if col.min}<small>{durationLabel(toMinutes(t) - toMinutes(col.min))}</small>{/if}
                </button>
              {:else}
                <!-- 기준 시각이 23:30 이후면 늘어놓을 칸이 없다 -->
                <p class="more">더 늦은 시각은<br />위 칸에 입력</p>
              {/each}
            </div>
          {/key}
        {/if}
      </div>
    {/each}
  </div>
  {#if end || value}
    <div class="foot">
      {#if end}<span class="hint">다른 시각은 위 칸에 입력</span>{/if}
      {#if value}<button type="button" onclick={clear}><ChipPill>지우기</ChipPill></button>{/if}
    </div>
  {/if}
</div>

<style>
  /* 떠 있는 카드 모양은 DatePicker 와 같다. 너비는 칸이 들어갈 만큼만 쓴다 */
  .time-picker {
    position: absolute;
    top: calc(100% + 12px);
    left: 50%;
    z-index: 8;
    width: max-content;
    padding: 10px;
    border-radius: 16px;
    background: var(--surface);
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.06),
      0 18px 44px rgb(16 24 40 / 0.18);
    transform: translateX(-50%);
    /* 놓는 쪽이 transform 으로 자리를 바꿔도 되도록 움직임은 translate · scale 로 따로 준다 */
    animation: drop 0.24s cubic-bezier(0.2, 0.9, 0.3, 1) both;
    color: var(--tx);
    cursor: default;
  }
  @keyframes drop {
    from {
      opacity: 0;
      translate: 0 -8px;
      scale: 0.96;
    }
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
    display: flex;
    gap: 10px;
  }
  .col {
    width: 104px;
  }
  /* 칸마다 길이(1.5시간)를 적는 칸과 그 짝. 드물게 나오는 「9시간 50분」까지 들어가는 너비다 */
  .wide {
    width: 124px;
  }
  .label {
    margin: 0 0 6px 4px;
    font-size: 12px;
    color: var(--tx-2);
  }
  input {
    display: block;
    width: 100%;
    height: 32px;
    margin-bottom: 6px;
    padding: 0;
    border: 1.5px solid var(--line);
    border-radius: 9px;
    outline: 0;
    background: none;
    font-size: 13.5px;
    font-weight: 600;
    text-align: center;
  }
  input:focus {
    border-color: var(--ac);
  }
  input::placeholder {
    font-weight: 400;
    color: var(--tx-3);
  }
  input:disabled {
    background: var(--fill);
  }
  /*
    여섯 칸 반이 보이고 나머지는 휠로 스크롤한다. 반만 보이는 칸이 아래에 더 있다는 표시다.
    좁은 칸에 Windows 스크롤 막대(위아래 화살표 포함)가 붙으면 숫자보다 눈에 띄어서 숨긴다.
    가운데 맞추기 계산(offsetTop)의 기준이 되도록 relative 로 둔다.
  */
  .slots,
  .empty {
    height: calc(6.5 * 30px);
  }
  .slots {
    position: relative;
    overflow-y: auto;
    scrollbar-width: none;
  }
  .slots button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    width: 100%;
    height: 30px;
    padding: 0 10px;
    border-radius: 8px;
    font-size: 13.5px;
    /* 줄 높이를 정수로 적는다. 물려받은 1.55 배(20.9px)로는 글자가 1px 위에 놓인다 */
    line-height: 20px;
    white-space: nowrap;
  }
  .slots small {
    font-size: 11.5px;
    color: var(--tx-2);
  }
  /* 고른 칸은 올려도 고른 모양(보라 바탕 · 흰 글자) 그대로 둔다. 옅은 바탕이 덮으면 흰 글자가 안 보인다 */
  .slots button:hover:not(.selected) {
    background: var(--ac-soft);
    color: var(--ac);
  }
  .slots .selected {
    background: var(--ac);
    color: #fff;
    font-weight: 700;
  }
  .slots .selected small {
    color: inherit;
    opacity: 0.85;
  }
  /* 「종료 없음」은 고른 값이 없다는 뜻이라 고른 시각보다 약하게 표시한다 */
  .slots .none.selected {
    background: var(--ac-soft);
    color: var(--ac);
    font-weight: 600;
  }
  .empty,
  .more {
    margin: 0;
    padding-top: 34px;
    font-size: 12.5px;
    line-height: 1.5;
    text-align: center;
    color: var(--tx-2);
  }
  .more {
    padding-top: 14px;
  }
  .foot {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    margin-top: 8px;
    padding-top: 8px;
    border-top: 1px solid var(--line);
    /* 옆의 「지우기」 칩과 같은 글자 크기 · 줄 높이라 둘의 세로 가운데가 맞는다 */
    font-size: 12.5px;
    line-height: 17px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .hint {
    margin-right: auto;
    padding-left: 4px;
  }
  .foot button:hover :global(.chip) {
    filter: brightness(0.96);
  }
</style>
