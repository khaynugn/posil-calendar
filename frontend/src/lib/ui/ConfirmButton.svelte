<!--
  지우기처럼 되돌릴 수 없는 동작에 쓰는 버튼. 한 번 누르면 확인 글로 바뀌고, 한 번 더 눌러야 실행된다.
  잠시 두거나 다른 곳을 누르면 원래대로 돌아간다.
-->
<script lang="ts">
  import Icon from "./Icon.svelte";
  import type { IconName } from "./icons";

  interface Props {
    icon: IconName;
    title: string;
    /** 한 번 누른 뒤에 보이는 확인 글 */
    confirmLabel?: string;
    /** 버튼 높이(px) */
    size?: number;
    iconSize?: number;
    onconfirm: () => void;
  }
  let { icon, title, confirmLabel = "삭제", size = 36, iconSize = 17, onconfirm }: Props = $props();

  const DISARM_MS = 3000;
  /** 확인 글로 바뀐 직후의 클릭은 무시한다. 무심코 두 번 누른 것(더블클릭)이 곧바로 실행되지 않게 한다. */
  const SETTLE_MS = 400;

  let armed = $state(false);
  let armedAt = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  function disarm() {
    armed = false;
    clearTimeout(timer);
  }

  function onclick(e: MouseEvent) {
    e.stopPropagation();
    if (armed) {
      if (performance.now() - armedAt < SETTLE_MS) return;
      disarm();
      onconfirm();
      return;
    }
    armed = true;
    armedAt = performance.now();
    timer = setTimeout(disarm, DISARM_MS);
  }
</script>

<button
  type="button"
  class="confirm-button"
  class:armed
  title={armed ? `한 번 더 누르면 ${confirmLabel}` : title}
  aria-label={armed ? `${confirmLabel} 확인` : title}
  style:--size="{size}px"
  {onclick}
  onblur={disarm}
>
  {#if armed}{confirmLabel}{:else}<Icon name={icon} size={iconSize} />{/if}
</button>

<style>
  .confirm-button {
    flex: none;
    display: grid;
    place-items: center;
    min-width: var(--size);
    height: var(--size);
    border-radius: 11px;
    color: var(--tx-2);
    font-size: 13px;
    font-weight: 600;
    white-space: nowrap;
  }
  .confirm-button:hover {
    background: var(--fill);
    color: var(--tx);
  }
  .armed,
  .armed:hover {
    padding: 0 11px;
    background: var(--red);
    color: #fff;
  }
</style>
