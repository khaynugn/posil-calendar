<script lang="ts">
  import { toast } from "$lib/state/toast.svelte";
</script>

{#if toast.message}
  <div class="toast" class:error={toast.isError} role="status">{toast.message}</div>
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
  .error {
    background: var(--red);
  }
</style>
