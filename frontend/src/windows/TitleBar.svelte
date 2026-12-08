<!--
  본 창의 제목 줄. 창에 Windows 기본 제목 줄이 없어서(internal/shell 의 Frameless) 여기서 직접 그린다.
  빈 곳을 끌면 창이 움직이고(--wails-draggable), 두 번 누르면 최대화가 켜지고 꺼진다.
-->
<script lang="ts">
  import { api } from "$lib/api";
  import { hotkeyKeys } from "$lib/core/hotkey";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import SearchBox from "$features/search/SearchBox.svelte";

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
<header class="titlebar" data-keep-selection {ondblclick}>
  <span class="logo"><Icon name="check" size={13} strokeWidth={3.2} /></span>
  <b>Work Planner</b>
  <div class="side-toggle">
    <IconButton icon="panelLeft" title={ui.sideCompact ? "왼쪽 메뉴 펴기 (Ctrl+B)" : "왼쪽 메뉴 좁히기 (Ctrl+B)"} active={!ui.sideCompact} onCanvas onclick={() => ui.toggleSide()} />
  </div>

  <div class="center"><SearchBox /></div>

  <div class="tools">
    <IconButton icon="bolt" title="빠른 입력 ({hotkeyKeys(prefs.settings.hotkey).join(' + ')})" onCanvas onclick={onquick} />
  </div>
  <div class="window-buttons">
    <button type="button" title="최소화" aria-label="최소화" onclick={() => run(api.windows.minimise())}><Icon name="minimise" {...WINDOW_GLYPH} /></button>
    <button type="button" title="최대화" aria-label="최대화" onclick={() => run(api.windows.toggleMaximise())}><Icon name="maximise" {...WINDOW_GLYPH} /></button>
    <button type="button" class="close" title={prefs.settings.closeToTray ? "닫기 (트레이로 숨김)" : "닫기 (프로그램 끝내기)"} aria-label="닫기" onclick={() => run(api.windows.close())}><Icon name="closeWindow" {...WINDOW_GLYPH} /></button>
  </div>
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
  .side-toggle,
  .center,
  .tools,
  .window-buttons {
    --wails-draggable: no-drag;
  }
  b {
    font-size: 14px;
  }
  .logo {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 7px;
    background: var(--ring);
    color: #fff;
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
