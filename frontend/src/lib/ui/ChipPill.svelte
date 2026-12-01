<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    /** 색상 각도. 없으면 회색 */
    hue?: number;
    /** 노란 칩 (우선순위 「보통」). 노랑은 같은 밝기에서 탁해 보여서 따로 맞춘 색을 쓴다 */
    yellow?: boolean;
    children: Snippet;
  }
  let { hue, yellow = false, children }: Props = $props();
</script>

<span class="chip" class:hue-soft={hue !== undefined && !yellow} class:yellow class:plain={hue === undefined && !yellow} style:--h={hue}>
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
  .yellow {
    background: var(--yellow-soft);
    color: var(--yellow-tx);
  }
</style>
