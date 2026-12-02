<!-- 여러 값 중 하나를 고르는 붙은 버튼 줄 -->
<script lang="ts" generics="V extends string | number">
  import type { Snippet } from "svelte";

  interface Option {
    value: V;
    label: string;
  }
  interface Props {
    options: readonly Option[];
    value: V;
    onchange: (value: V) => void;
    /** 버튼 안을 직접 그리고 싶을 때 (기본은 label 글자). 두 번째 값은 지금 골라진 버튼인지 */
    option?: Snippet<[Option, boolean]>;
  }
  let { options, value, onchange, option }: Props = $props();
</script>

<div class="segmented" role="group">
  {#each options as o (o.value)}
    {@const selected = o.value === value}
    <button type="button" class:selected title={o.label} aria-pressed={selected} onclick={() => !selected && onchange(o.value)}>
      {#if option}{@render option(o, selected)}{:else}{o.label}{/if}
    </button>
  {/each}
</div>

<style>
  .segmented {
    display: inline-flex;
    gap: 2px;
    padding: 4px;
    border-radius: var(--r-md);
    background: var(--fill);
  }
  button {
    display: flex;
    align-items: center;
    gap: 7px;
    height: 30px;
    /* 좁은 자리에 놓는 쪽이 --segment-pad 로 줄일 수 있다 */
    padding: 0 var(--segment-pad, 13px);
    border-radius: 9px;
    font-size: 13.5px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .selected {
    background: var(--surface);
    color: var(--tx);
    font-weight: 600;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.04),
      0 1px 3px rgb(0 0 0 / 0.09);
  }
</style>
