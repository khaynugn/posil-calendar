<!--
  빠른 입력 창: 다른 프로그램을 쓰는 중에 전역 단축키로 뜨는 작은 창.
  추가하면 입력 카드는 걷고 「12/4 (금)에 추가」 알림만 잠깐 보여 준 뒤 창을 닫는다.
  창이 곧 카드다. 창은 투명하고 카드가 둥근 반투명 흰 바탕을 그린다.
  창 높이는 카드 높이에 맞춘다. 기한 달력 같은 팝업은 카드 안에서 아래로 펼쳐진다.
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

  /** 카드 높이가 바뀔 때마다(팝업 · 미리 보기 줄) 창 높이를 맞춘다. */
  function fitWindow(node: HTMLElement) {
    const observer = new ResizeObserver(() => api.windows.fitQuick(Math.ceil(node.offsetHeight)).catch((e) => toast.error(e)));
    observer.observe(node);
    return { destroy: () => observer.disconnect() };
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
</script>

<svelte:window {onkeydown} />

<div class="card" class:away={confirming} use:fitWindow>
  <QuickAdd bind:this={quickAdd} variant="window" {onadded} />
</div>
<!-- 추가 확인과 저장 실패 이유가 여기에 뜬다. 실패하면 창이 닫히지 않는다. 창이 카드 높이라 가운데에 띄운다 -->
<Toast center />

<style>
  :global(html),
  :global(body) {
    background: transparent;
  }
  /* 확인 알림만 보여 주는 동안: 자리는 그대로 두고 보이지만 않게 한다 (입력 칸의 커서가 유지된다) */
  .away {
    visibility: hidden;
  }
  /* 창은 투명해서 카드의 둥근 모서리 바깥은 뒤 화면이 그대로 보인다. 흰색을 조금 비워 뒤 화면이 옅게 비치게 한다 */
  /* 모서리는 한 줄 높이(입력 칸 46 + 위아래 여백 6 · 6 = 58)의 절반이라 한 줄일 때 양 끝이 반원이다. 앱 안의 입력 칸(QuickAdd .inline)도 같은 모양 */
  .card {
    position: relative;
    padding: 6px 12px;
    border-radius: 29px;
    background: rgb(255 255 255 / 0.85);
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
