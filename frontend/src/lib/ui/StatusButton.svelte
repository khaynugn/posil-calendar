<!-- 누르면 다음 상태로 넘어가는 상태 동그라미 -->
<script lang="ts">
  import type { Status } from "$lib/api";
  import { STATUS_LABEL } from "$lib/core/tasks";
  import StatusIcon from "./StatusIcon.svelte";

  interface Props {
    status: Status;
    /** 동그라미 지름(px) */
    size?: number;
    onclick: () => void;
  }
  let { status, size = 18, onclick }: Props = $props();

  const title = $derived(`${STATUS_LABEL[status] ?? ""} · 눌러서 다음 상태로`);
</script>

<!-- 막대나 목록 줄 안에 놓이므로, 누른 것이 바깥(상세 열기 · 끌기)으로 번지지 않게 한다 -->
<button
  type="button"
  class="status-button"
  {title}
  aria-label={title}
  style:--size="{size + 8}px"
  onclick={(e) => {
    e.stopPropagation();
    onclick();
  }}
>
  <StatusIcon {status} {size} />
</button>

<style>
  .status-button {
    flex: none;
    display: grid;
    place-items: center;
    width: var(--size);
    height: var(--size);
    border-radius: 50%;
    color: inherit;
  }
  .status-button:hover {
    background: rgb(0 0 0 / 0.06);
  }
</style>
