<!--
  버튼 바로 아래에 뜨는 세로 목록. 고른 항목 오른쪽에 체크 표시가 붙는다.
  부모는 position: relative 인 자리에 이 부품을 넣는다. 닫는 것(바깥 누르기 · Esc)은 부모가 맡는다.
  multiple 이면 여러 개를 켜고 끄는 목록이다 (태그). footer 는 목록 아래 칸 (새 태그 입력 등).
-->
<script lang="ts" generics="T">
  import type { Snippet } from "svelte";
  import Icon from "./Icon.svelte";

  interface Props {
    items: readonly T[];
    isSelected: (item: T) => boolean;
    onpick: (item: T) => void;
    /** 항목 하나를 그린다 */
    children: Snippet<[T]>;
    multiple?: boolean;
    footer?: Snippet;
  }
  let { items, isSelected, onpick, children, multiple = false, footer }: Props = $props();
</script>

<div class="list-menu" role="menu">
  {#each items as item, i (i)}
    {@const selected = isSelected(item)}
    <button type="button" role={multiple ? "menuitemcheckbox" : "menuitemradio"} aria-checked={selected} onclick={() => onpick(item)}>
      <span class="label">{@render children(item)}</span>
      {#if selected}<Icon name="check" size={14} />{/if}
    </button>
  {/each}
  {#if footer}
    {#if items.length > 0}<hr />{/if}
    {@render footer()}
  {/if}
</div>

<style>
  /* 모양은 업무 오른쪽 단추 메뉴(TaskMenu)와 같다 */
  .list-menu {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    z-index: 8;
    display: flex;
    flex-direction: column;
    min-width: 160px;
    max-height: 320px;
    overflow-y: auto;
    padding: 5px;
    border-radius: var(--r-md);
    background: var(--surface);
    box-shadow: var(--shadow-pop);
    animation: float-in 0.24s cubic-bezier(0.2, 0.9, 0.3, 1) both;
  }
  button {
    flex: none;
    display: flex;
    align-items: center;
    gap: 10px;
    height: 34px;
    padding: 0 10px;
    border-radius: var(--r-sm);
    font-size: 13.5px;
    color: var(--tx);
    white-space: nowrap;
  }
  button:hover,
  button:focus-visible {
    background: var(--fill);
    outline: 0;
  }
  .label {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 9px;
    min-width: 0;
  }
  button > :global(svg) {
    color: var(--tx-2);
  }
  hr {
    flex: none;
    margin: 4px 6px;
    border: 0;
    border-top: 1px solid var(--line);
  }
</style>
