<!-- 아이콘만 있는 네모 버튼 -->
<script lang="ts">
  import Icon from "./Icon.svelte";
  import type { IconName } from "./icons";

  interface Props {
    icon: IconName;
    /** 마우스를 올렸을 때 뜨는 설명. 아이콘만 있으므로 꼭 적는다 */
    title: string;
    /** 버튼 한 변(px) */
    size?: number;
    iconSize?: number;
    /** 켜져 있는 상태로 보이게 한다 */
    active?: boolean;
    /** 색 바탕(메뉴 · 제목 줄) 위에 놓일 때: 올렸을 때 흰빛으로 밝힌다 */
    onCanvas?: boolean;
    onclick: (e: MouseEvent) => void;
  }
  let { icon, title, size = 36, iconSize = 17, active = false, onCanvas = false, onclick }: Props = $props();
</script>

<button type="button" class="icon-button" class:active class:on-canvas={onCanvas} {title} aria-label={title} style:--size="{size}px" {onclick}>
  <Icon name={icon} size={iconSize} />
</button>

<style>
  .icon-button {
    flex: none;
    display: grid;
    place-items: center;
    width: var(--size);
    height: var(--size);
    border-radius: 11px;
    color: var(--tx-2);
  }
  .icon-button:hover {
    background: var(--fill);
    color: var(--tx);
  }
  .on-canvas:hover {
    background: var(--glass);
  }
  .active {
    background: var(--ac-soft);
    color: var(--ac);
  }
</style>
