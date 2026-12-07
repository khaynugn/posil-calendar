<script lang="ts">
  import { toast } from "$lib/state/toast.svelte";
  import Icon from "./Icon.svelte";

  interface Props {
    /** 창 위아래 가운데에 띄운다 (창이 작은 빠른 입력 창). 아니면 창 아래쪽. 빠른 입력 창은 뒤가 바탕화면이라 어두워도 보이게 보라 바탕에 체크를 붙인다 */
    center?: boolean;
  }
  let { center = false }: Props = $props();
</script>

{#if toast.message}
  <div class="toast" class:center class:error={toast.isError} role="status">
    {#if center && !toast.isError}<Icon name="checkCircle" size={16} />{/if}{toast.message}
  </div>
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
    display: flex;
    align-items: center;
    gap: 8px;
    height: fit-content;
    margin-block: auto;
    padding: 12px 22px 12px 18px;
    background: var(--ac);
    font-size: 15px;
    font-weight: 600;
    line-height: 22px;
    white-space: nowrap;
    /* 창 높이가 입력칸 높이(83px)라 그림자가 창 끝에서 잘리지 않게 작게 둔다 */
    box-shadow:
      0 0 0 2px rgb(255 255 255 / 0.85),
      0 4px 12px rgb(0 0 0 / 0.25);
  }
  .error {
    background: var(--red);
  }
</style>
