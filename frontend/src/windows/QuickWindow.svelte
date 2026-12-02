<!--
  빠른 입력 창: 다른 프로그램을 쓰는 중에 전역 단축키로 뜨는 작은 창.
  추가하면 입력 카드는 걷고 「12/4 (금)에 추가」 알림만 잠깐 보여 준 뒤 창을 닫는다.
  창 자체는 투명하고, 그 안에 살짝 비치는 흰 카드를 그린다. 기한 달력 같은 팝업은 카드 아래의 투명한 자리에 뜬다.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { EVENTS, onEvent } from "$lib/api/events";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import Toast from "$lib/ui/Toast.svelte";
  import QuickAdd from "$features/quickadd/QuickAdd.svelte";

  /** 추가 확인 알림을 보여 주는 시간(ms). 이 동안 입력 카드는 걷혀 있다 */
  const CONFIRM_MS = 1100;

  let quickAdd: ReturnType<typeof QuickAdd> | undefined = $state();
  /** 방금 추가해서 확인 알림만 보여 주는 중 */
  let confirming = $state(false);
  let closeTimer: ReturnType<typeof setTimeout> | undefined;

  const hide = () => api.windows.hideQuick().catch((e) => toast.error(e));

  /** 확인 알림을 보여 주던 중이면 그만두고 입력 카드를 다시 보여 준다. */
  function showCard() {
    clearTimeout(closeTimer);
    confirming = false;
  }

  function onadded() {
    confirming = true;
    closeTimer = setTimeout(() => {
      showCard();
      hide();
    }, CONFIRM_MS);
  }

  onMount(() => {
    data.start();
    prefs.start(); // "다음주 수요일" 같은 말을 풀 때 주 시작 요일 설정이 필요하다
    const stops = [
      // 창은 숨겼다 다시 보여 주는 방식이라, 나타날 때마다 지난 글과 고른 값, 지난 알림을 지우고 커서를 둔다.
      onEvent(EVENTS.quickShown, () => {
        showCard();
        toast.hide();
        quickAdd?.reset();
        quickAdd?.focus();
      }),
      // 이미 떠 있을 때 단축키를 또 누른 것: 적던 글은 그대로 둔다. 확인 알림 중이었으면 바로 다음 입력을 받는다.
      onEvent(EVENTS.quickAgain, () => {
        if (confirming) toast.hide();
        showCard();
        quickAdd?.focus();
      }),
    ];
    return () => stops.forEach((stop) => stop());
  });

  function onkeydown(e: KeyboardEvent) {
    // 팝업이 열려 있을 때의 Esc 는 입력 칸이 먼저 받아 팝업만 닫는다.
    if (e.key === "Escape" && !e.defaultPrevented) {
      showCard();
      hide();
    }
  }

  /** 카드와 팝업 바깥(투명한 부분)을 누르면 닫는다. */
  function onclick(e: MouseEvent) {
    if (e.target === e.currentTarget) hide();
  }
</script>

<svelte:window {onkeydown} />

<div class="backdrop" role="presentation" {onclick}>
  <div class="card" class:away={confirming}>
    <QuickAdd bind:this={quickAdd} variant="window" {onadded} />
  </div>
</div>
<!-- 추가 확인과 저장 실패 이유가 여기에 뜬다. 실패하면 창이 닫히지 않는다 -->
<Toast />

<style>
  :global(html),
  :global(body) {
    background: transparent;
  }
  /* 알림은 창 아래가 아니라 입력 카드가 있던 자리에 띄운다 (창의 아래쪽은 팝업용으로 비워 둔 투명한 자리다) */
  :global(.toast) {
    top: 30px;
    bottom: auto;
  }
  /* 확인 알림만 보여 주는 동안: 자리는 그대로 두고 보이지만 않게 한다 (입력 칸의 커서가 유지된다) */
  .away {
    visibility: hidden;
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
