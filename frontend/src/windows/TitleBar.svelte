<!--
  본 창의 제목 줄. 창에 Windows 기본 제목 줄이 없어서(internal/shell 의 Frameless) 여기서 직접 그린다.
  Mac 은 운영체제 창 버튼(왼쪽 위 신호등)이 이 줄 위에 얹히므로, 직접 그린 창 버튼을 빼고 왼쪽 자리를 비운다.
  빈 곳을 끌면 창이 움직이고(--wails-draggable), 두 번 누르면 최대화가 켜지고 꺼진다.
-->
<script lang="ts">
  import { api } from "$lib/api";
  import { hotkeyKeys } from "$lib/core/hotkey";
  import { isMac } from "$lib/core/platform";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import SearchBox from "$features/search/SearchBox.svelte";
  import appIcon from "../../../build/appicon.svg";

  interface Props {
    /** 번개 버튼: 할 일 추가 칸으로 커서를 옮긴다 */
    onquick: () => void;
  }
  let { onquick }: Props = $props();

  const run = (work: Promise<void>) => work.catch((e) => toast.error(e));

  // 창 버튼 아이콘을 그리는 값. 굵기 2.4 는 12px 에서 1.2px 로, 다른 아이콘(17px 에 굵기 1.7)과 같은 굵기다.
  // 크기 12 는 선의 중심을 픽셀 한가운데에 놓는 값이라 바꾸면 선이 흐려진다 (lib/ui/icons.ts 설명).
  const WINDOW_GLYPH = { size: 12, strokeWidth: 2.4 };

  function ondblclick(e: MouseEvent) {
    // 검색 칸이나 버튼을 두 번 누른 것은 창 크기를 바꾸지 않는다.
    if (e.target instanceof Element && e.target.closest("button, input, label")) return;
    run(api.windows.toggleMaximise());
  }
</script>

<!-- 두 번 눌러 최대화하는 것은 마우스 편의 기능이다. 같은 동작이 오른쪽 창 버튼에도 있다 -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<header class="titlebar" class:mac={isMac} data-keep-selection {ondblclick}>
  <img class="logo" src={appIcon} alt="" />
  <b>포실 캘린더</b>

  <div class="center"><SearchBox /></div>

  <div class="tools">
    <IconButton icon="bolt" title="빠른 입력 ({hotkeyKeys(prefs.settings.hotkey).join(' + ')})" onCanvas onclick={onquick} />
  </div>
  {#if !isMac}
    <div class="window-buttons">
      <button type="button" title="최소화" aria-label="최소화" onclick={() => run(api.windows.minimise())}><Icon name="minimise" {...WINDOW_GLYPH} /></button>
      <button type="button" title="최대화" aria-label="최대화" onclick={() => run(api.windows.toggleMaximise())}><Icon name="maximise" {...WINDOW_GLYPH} /></button>
      <button type="button" class="close" title={prefs.settings.closeToTray ? "닫기 (트레이로 숨김)" : "닫기 (프로그램 끝내기)"} aria-label="닫기" onclick={() => run(api.windows.close())}><Icon name="closeWindow" {...WINDOW_GLYPH} /></button>
    </div>
  {/if}
</header>

<style>
  .titlebar {
    position: relative;
    display: flex;
    align-items: center;
    gap: 10px;
    padding-left: 20px;
    /* 이 줄의 빈 곳을 끌면 창이 움직인다 (Wails 런타임이 이 값을 읽는다) */
    --wails-draggable: drag;
    user-select: none;
  }
  /* 누르거나 글을 쓰는 곳은 끌기에서 뺀다 */
  .center,
  .tools,
  .window-buttons {
    --wails-draggable: no-drag;
  }
  /* 한글 제목은 글자 상자 가운데보다 잉크가 1px 높게 찍혀서, 로고와 잉크 가운데를 맞추려고 1px 내린다 (2026-12-08 측정: 25.1px 대 26.0px) */
  b {
    position: relative;
    top: 1px;
    font-size: 14px;
  }
  /* 아이콘 그림은 네 둘레에 투명 여백이 있어서 24px 로 그리면 보이는 크기가 22px 이다. 음수 여백으로 글자 자리를 그대로 둔다 */
  .logo {
    width: 24px;
    height: 24px;
    margin: -1px;
  }
  /* 검색 칸은 양옆 내용의 너비와 상관없이 창의 정가운데에 둔다 */
  .center {
    position: absolute;
    left: 50%;
    top: 50%;
    /* 아래로 펼쳐지는 검색 결과가 달력 머리 줄(입력 칸과 그 팝업)보다 위에 와야 한다 */
    z-index: 20;
    transform: translate(-50%, -50%);
  }
  .tools {
    margin-left: auto;
  }
  /* Mac: 신호등 버튼 세 개(왼쪽에서 약 80px)를 비켜 로고를 놓고, 오른쪽 끝은 창 버튼 대신 여백을 둔다 */
  .mac {
    padding: 0 14px 0 88px;
  }
  .window-buttons {
    display: flex;
    align-self: stretch;
  }
  .window-buttons button {
    display: grid;
    place-items: center;
    width: 48px;
    color: var(--tx-2);
  }
  .window-buttons button:hover {
    background: var(--glass);
    color: var(--tx);
  }
  .window-buttons .close:hover {
    background: var(--red);
    color: #fff;
  }
</style>
