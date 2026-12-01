<!-- 글자로 된 가벼운 버튼. 아이콘을 앞에 붙일 수 있고, 켜고 끄는 버튼으로도 쓴다 -->
<script lang="ts">
  import type { Snippet } from "svelte";
  import Icon from "./Icon.svelte";
  import type { IconName } from "./icons";

  interface Props {
    icon?: IconName;
    /** 켜져 있는 상태로 보이게 한다 */
    active?: boolean;
    title?: string;
    onclick: (e: MouseEvent) => void;
    children: Snippet;
  }
  let { icon, active = false, title, onclick, children }: Props = $props();
</script>

<button type="button" class="text-button" class:active {title} aria-pressed={active} {onclick}>
  {#if icon}<Icon name={icon} />{/if}
  {@render children()}
</button>

<style>
  .text-button {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 36px;
    padding: 0 13px;
    border-radius: 11px;
    font-size: 14px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .text-button:hover {
    background: var(--fill);
    color: var(--tx);
  }
  .active,
  .active:hover {
    background: var(--ac-soft);
    color: var(--ac);
  }
</style>
