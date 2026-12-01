<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    /** 색상 각도. 없으면 회색 */
    hue?: number;
    children: Snippet;
  }
  let { hue, children }: Props = $props();
</script>

<span class="chip" class:hue-soft={hue !== undefined} class:plain={hue === undefined} style:--h={hue}>
  {@render children()}
</span>

<style>
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    flex: none;
    height: 24px;
    padding: 0 10px;
    border-radius: 99px;
    font-size: 12.5px;
    font-weight: 500;
    white-space: nowrap;
  }
  .plain {
    background: var(--fill);
    color: var(--tx-2);
  }
</style>
