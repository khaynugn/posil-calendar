<!--
  버튼 바로 아래에 뜨는 가로 칩 줄. 칩들이 가운데에서 양옆으로 퍼지며 나타난다.
  부모는 position: relative 인 자리에 이 부품을 넣는다. inline 이면 떠 있지 않고 놓인 자리에 펼쳐진다.
  사용자가 요청한 움직임이라 Windows 의 애니메이션 끄기 설정과 상관없이 재생한다.
-->
<script lang="ts" generics="T">
  import type { Snippet } from "svelte";

  interface Props {
    items: readonly T[];
    /** 지금 골라져 있는 항목인지 */
    isSelected: (item: T) => boolean;
    onpick: (item: T) => void;
    /** 항목 하나를 그린다 (보통 ChipPill) */
    children: Snippet<[T]>;
    inline?: boolean;
  }
  let { items, isSelected, onpick, children, inline = false }: Props = $props();

  /** 칩 하나가 가운데에서 떨어져 있는 거리의 단위(px). 줄이 길수록 바깥 칩이 멀리서 날아온다. */
  const STEP = 52;
</script>

<div class="menu" class:inline role="menu">
  {#each items as item, i (i)}
    <button
      type="button"
      role="menuitemradio"
      aria-checked={isSelected(item)}
      class:selected={isSelected(item)}
      style:--dx="{((items.length - 1) / 2 - i) * STEP}px"
      onclick={() => onpick(item)}
    >
      {@render children(item)}
    </button>
  {/each}
</div>

<style>
  .menu {
    position: absolute;
    top: calc(100% + 12px);
    left: 50%;
    z-index: 8;
    display: flex;
    gap: 6px;
    padding: 7px;
    border-radius: 99px;
    transform: translateX(-50%);
    white-space: nowrap;
  }
  .inline {
    position: relative;
    top: auto;
    left: auto;
    transform: none;
  }
  /* 바탕은 가운데에서 가로로 펴진다 */
  .menu::before {
    content: "";
    position: absolute;
    inset: 0;
    z-index: -1;
    border-radius: 99px;
    background: var(--surface);
    box-shadow: var(--shadow-pop);
    animation: bg 0.3s cubic-bezier(0.2, 0.9, 0.3, 1) both;
  }
  button {
    display: inline-flex;
    border-radius: 99px;
    animation: chip 0.4s cubic-bezier(0.16, 1, 0.3, 1) both;
  }
  /* 13.5px 한글은 11줄로 그려져서 높이를 홀수로 둔다 (ChipPill 의 설명 참고) */
  button :global(.chip) {
    height: 29px;
    padding: 0 13px;
    font-size: 13.5px;
    line-height: 19px;
  }
  button:hover :global(.chip) {
    filter: brightness(0.96);
  }
  .selected :global(.chip) {
    box-shadow: 0 0 0 1.5px currentColor;
  }
  @keyframes bg {
    from {
      transform: scaleX(0.2);
      opacity: 0;
    }
  }
  @keyframes chip {
    from {
      transform: translateX(var(--dx)) scale(0.5);
      opacity: 0;
    }
  }
</style>
