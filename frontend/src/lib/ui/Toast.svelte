<script lang="ts">
  import { toast } from "$lib/state/toast.svelte";

  interface Props {
    /** 창 위아래 가운데에 띄운다 (창이 작은 빠른 입력 창). 아니면 창 아래쪽 */
    center?: boolean;
  }
  let { center = false }: Props = $props();
</script>

{#if toast.message}
  <div class="toast" class:center class:error={toast.isError} role="status">{toast.message}</div>
{/if}

<style>
  .toast {
    position: fixed;
    left: 50%;
    bottom: 40px;
    z-index: 30;
    transform: translateX(-50%);
    max-width: min(720px, 90vw);
    padding: 11px 20px;
    border-radius: 99px;
    background: var(--tx);
    color: #fff;
    font-size: 14px;
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.2);
  }
  /* 가로 가운데 맞춤에 transform 을 쓰고 있어서, 세로는 위아래 0 + margin auto 로 맞춘다 */
  .center {
    top: 0;
    bottom: 0;
    height: fit-content;
    margin-block: auto;
  }
  .error {
    background: var(--red);
  }
</style>
