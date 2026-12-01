<!--
  빠른 입력 창: 다른 프로그램을 쓰는 중에 전역 단축키로 뜨는 작은 창.
  창 자체는 투명하고, 그 안에 살짝 비치는 흰 카드를 그린다.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { EVENTS, onEvent } from "$lib/api/events";
  import { data } from "$lib/state/data.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import QuickAdd from "$features/quickadd/QuickAdd.svelte";

  let quickAdd: ReturnType<typeof QuickAdd> | undefined = $state();

  const hide = () => api.windows.hideQuick().catch((e) => toast.error(e));

  onMount(() => {
    data.start();
    // 창은 숨겼다 다시 보여 주는 방식이라, 나타날 때마다 지난 글을 지우고 커서를 둔다.
    return onEvent(EVENTS.quickShown, () => {
      quickAdd?.reset();
      quickAdd?.focus();
    });
  });

  function onkeydown(e: KeyboardEvent) {
    if (e.key === "Escape") hide();
  }
</script>

<svelte:window {onkeydown} />

<!-- 카드 바깥(투명한 부분)을 누르면 닫는다 -->
<div class="backdrop" role="presentation" onclick={hide}>
  <div class="card" role="presentation" onclick={(e) => e.stopPropagation()}>
    <QuickAdd bind:this={quickAdd} variant="window" onadded={hide} />
  </div>
</div>

<style>
  :global(html),
  :global(body) {
    background: transparent;
  }
  .backdrop {
    height: 100%;
    padding: 14px 30px;
  }
  .card {
    position: relative;
    padding: 10px 12px 2px;
    border-radius: 24px;
    background: rgb(255 255 255 / 0.92);
    box-shadow:
      0 0 0 7px oklch(0.8 0.1 285 / 0.14),
      0 14px 34px rgb(20 20 60 / 0.3);
  }
  /* 그라데이션 테두리: 안쪽을 비워 테두리만 남긴다 */
  .card::before {
    content: "";
    position: absolute;
    inset: 0;
    padding: 2px;
    border-radius: inherit;
    background: var(--ring);
    mask:
      linear-gradient(#000 0 0) content-box,
      linear-gradient(#000 0 0);
    mask-composite: exclude;
    pointer-events: none;
  }
</style>
