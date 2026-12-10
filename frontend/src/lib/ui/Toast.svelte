<script lang="ts">
  import { fade } from "svelte/transition";
  import { toast } from "$lib/state/toast.svelte";
  import Icon from "./Icon.svelte";

  interface Props {
    /** 창 위아래 가운데에 띄운다 (창이 작은 빠른 입력 창). 아니면 창 아래쪽. 빠른 입력 창은 뒤가 바탕화면이라 어두워도 보이게 보라 바탕에 체크를 붙인다 */
    center?: boolean;
  }
  let { center = false }: Props = $props();
</script>

<!-- 빠른 입력 창(center)은 알림을 걷자마자 창을 숨긴다. 흐려지는 도중에 숨으면 다음에 열 때 지난 알림이 보이므로 바로 지운다 -->
{#if toast.message}
  <div class="toast" class:center class:error={toast.isError} role="status" out:fade={{ duration: center ? 0 : 160 }}>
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
    animation: rise 0.24s cubic-bezier(0.2, 0.9, 0.3, 1) both;
  }
  /* 아래에서 떠오른다. 가로 가운데 맞춤에 transform 을 쓰고 있어서 겹치지 않게 translate 속성으로 움직인다 */
  @keyframes rise {
    from {
      opacity: 0;
      translate: 0 12px;
    }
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
    /* 창이 투명해서 반투명한 테두리는 바탕화면 위에서 지저분하게 보인다. 테두리 없이, 창 끝에서 잘리지 않을 작은 그림자만 둔다 */
    box-shadow: 0 4px 12px rgb(0 0 0 / 0.22);
  }
  .error {
    background: var(--red);
  }
</style>
