<!--
  빠른 입력 창: 다른 프로그램을 쓰는 중에 전역 단축키로 뜨는 작은 창.
  추가하면 입력 카드는 걷고 「12/4 (금)에 추가」 알림만 잠깐 보여 준 뒤 창을 닫는다.
  창은 투명하고, 한 줄 입력칸(달력 머리 줄과 같은 모양)은 QuickAdd 가 그린다.
  창 높이는 내용 높이에 맞춘다. 기한 달력 같은 팝업은 입력 카드 아래의 투명한 자리에 따로 뜬다.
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

  /** 추가 확인 알림을 보여 주는 시간(ms). 이 동안 입력칸은 걷혀 있다. 읽고 넘어갈 만큼 둔다 (1.1초는 너무 짧았다) */
  const CONFIRM_MS = 1800;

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

  /**
   * 알림을 보여 준 뒤 창을 닫는다. 알림을 먼저 걷어 빈 화면을 한 번 그린 다음 닫고, 입력칸은 창이 숨은 뒤에 되살린다.
   * 입력칸을 먼저 되살리면 닫히기 직전에 입력칸과 알림이 겹쳐 번쩍이고, 다음에 열 때도 그 화면이 잠깐 보인다.
   */
  function onadded() {
    confirming = true;
    closeTimer = setTimeout(async () => {
      toast.hide();
      await new Promise(requestAnimationFrame);
      await hide();
      showCard();
    }, CONFIRM_MS);
  }

  /** 카드 높이가 바뀔 때마다(팝업을 펼치고 접을 때) 창 높이를 맞춘다. */
  function fitWindow(node: HTMLElement) {
    const observer = new ResizeObserver(() => api.windows.fitQuick(Math.ceil(node.offsetHeight)).catch((e) => toast.error(e)));
    observer.observe(node);
    return { destroy: () => observer.disconnect() };
  }

  onMount(() => {
    data.startChips();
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
  /* 창은 투명하다. 입력칸(QuickAdd .window .box)의 그림자가 창 끝에서 잘리지 않게 둘레를 비워 둔다 (창 너비 · 높이는 shell.go) */
  .card {
    padding: 12px 18px 24px;
  }
</style>
