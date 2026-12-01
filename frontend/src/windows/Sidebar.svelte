<!-- 왼쪽 메뉴: 화면 이름과 칩 목록. 칩을 누르면 그 칩이 붙은 것만 보고, 여기서 칩을 만들고 지운다 -->
<script lang="ts">
  import { Kind, Status } from "$lib/api";
  import { CHIP_HUES } from "$lib/core/palette";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import ConfirmButton from "$lib/ui/ConfirmButton.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";

  let formOpen = $state(false);
  let name = $state("");
  let hue = $state<number>(CHIP_HUES[0]);

  // 칩마다 아직 끝나지 않은 업무 수
  const openCount = $derived.by(() => {
    const counts = new Map<number, number>();
    for (const task of data.tasks) {
      if (task.kind !== Kind.KindTask || task.status === Status.StatusDone) continue;
      for (const id of task.chipIds) counts.set(id, (counts.get(id) ?? 0) + 1);
    }
    return counts;
  });

  function toggleForm() {
    formOpen = !formOpen;
    name = "";
  }

  async function onkeydown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      e.preventDefault(); // 창의 다른 Esc 처리(날짜 선택 풀기 등)로 넘어가지 않게 한다
      formOpen = false;
      return;
    }
    if (e.key !== "Enter" || e.isComposing || !name.trim()) return;
    if (await actions.createChip(name.trim(), hue)) formOpen = false;
  }

  /** 폼이 열리면 이름 칸에 바로 쓸 수 있게 한다. */
  function focusOnOpen(node: HTMLInputElement) {
    node.focus();
  }
</script>

<nav class="side">
  <div class="item current"><span class="tile hue-soft" style:--h={250}><Icon name="calendar" size={16} /></span>달력</div>

  <div class="label">
    칩
    <IconButton icon={formOpen ? "x" : "plus"} title={formOpen ? "닫기" : "칩 만들기"} size={30} iconSize={15} onCanvas onclick={toggleForm} />
  </div>

  {#each data.chips as chip (chip.id)}
    <div class="chip-row" class:current={ui.chipId === chip.id}>
      <button type="button" class="item" title="이 칩만 보기" aria-pressed={ui.chipId === chip.id} onclick={() => ui.toggleChip(chip.id)}>
        <i class="dot hue-dot" style:--h={chip.hue}></i>
        <span class="name">{chip.name}</span>
        <span class="count">{openCount.get(chip.id) ?? ""}</span>
      </button>
      <span class="remove"><ConfirmButton icon="x" title="칩 지우기" size={26} iconSize={13} onconfirm={() => actions.removeChip(chip)} /></span>
    </div>
  {/each}

  {#if formOpen}
    <div class="form">
      <input use:focusOnOpen bind:value={name} {onkeydown} placeholder="칩 이름" autocomplete="off" spellcheck="false" />
      <div class="swatches">
        {#each CHIP_HUES as h (h)}
          <button type="button" class="hue-dot" class:picked={hue === h} style:--h={h} title="색 선택" aria-label="색 선택" aria-pressed={hue === h} onclick={() => (hue = h)}></button>
        {/each}
      </div>
    </div>
  {/if}
</nav>

<style>
  .side {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-height: 0;
    padding: 6px 14px 0;
    overflow: auto;
  }
  .item {
    flex: none;
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    height: 42px;
    padding: 0 12px 0 9px;
    border-radius: var(--r-md);
    color: #3d4350;
    font-size: 14.5px;
    text-align: left;
  }
  button.item:hover {
    background: rgb(255 255 255 / 0.5);
  }
  .current.item,
  .current > .item {
    background: var(--surface);
    color: var(--tx);
    font-weight: 600;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.04),
      0 2px 6px rgb(40 40 90 / 0.06);
  }
  .tile {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: var(--r-sm);
  }
  .label {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin: 22px 0 4px 12px;
    font-size: 12.5px;
    color: var(--tx-2);
  }
  .dot {
    flex: none;
    width: 10px;
    height: 10px;
    margin: 0 8px;
    border-radius: 50%;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .count {
    font-size: 12.5px;
    font-weight: 400;
    color: var(--tx-2);
  }

  /* 칩 한 줄: 마우스를 올리면 업무 수 자리에 지우기 버튼이 나타난다 */
  .chip-row {
    position: relative;
    flex: none;
  }
  .remove {
    position: absolute;
    top: 8px;
    right: 6px;
    opacity: 0;
  }
  .chip-row:hover .remove,
  .remove:focus-within {
    opacity: 1;
  }
  .chip-row:hover .count,
  .chip-row:focus-within .count {
    visibility: hidden;
  }

  /* 칩 만들기: 이름을 적고 색을 고른 뒤 Enter */
  .form {
    padding: 8px 2px 4px;
  }
  .form input {
    width: 100%;
    height: 36px;
    padding: 0 12px;
    border: 0;
    border-radius: 10px;
    outline: 0;
    background: var(--surface);
    box-shadow: 0 0 0 1px rgb(0 0 0 / 0.07);
    font-size: 14px;
  }
  .swatches {
    display: flex;
    gap: 9px;
    margin: 12px 10px 0;
  }
  .swatches button {
    width: 16px;
    height: 16px;
    border-radius: 50%;
  }
  /* 고른 색은 같은 색 고리를 한 겹 두른다 (안쪽 흰 띠로 띄운다) */
  .swatches .picked {
    outline: 2px solid oklch(0.76 0.13 var(--h));
    outline-offset: 2px;
  }
</style>
