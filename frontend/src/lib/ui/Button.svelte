<!-- 글자가 있는 버튼. 화면에서 가장 중요한 동작 하나만 primary 로 두고 나머지는 기본(옅은 바탕)으로 둔다 -->
<script lang="ts">
  import type { Snippet } from "svelte";
  import Icon from "./Icon.svelte";
  import type { IconName } from "./icons";

  interface Props {
    icon?: IconName;
    primary?: boolean;
    onclick: (e: MouseEvent) => void;
    children: Snippet;
  }
  let { icon, primary = false, onclick, children }: Props = $props();
</script>

<button type="button" class="button" class:primary {onclick}>
  {#if icon}<Icon name={icon} size={16} />{/if}
  {@render children()}
</button>

<style>
  .button {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 38px;
    padding: 0 17px;
    border-radius: 11px;
    background: var(--fill);
    font-size: 14px;
    font-weight: 500;
    white-space: nowrap;
  }
  .button:hover {
    background: var(--fill-strong);
  }
  .primary {
    background: var(--ac);
    color: #fff;
    font-weight: 600;
  }
  .primary:hover {
    background: var(--ac);
    filter: brightness(0.94);
  }
</style>
