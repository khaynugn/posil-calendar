<!--
  달력 오른쪽 칸. 보여 주는 것은 세 가지 중 하나다.
  업무를 열었으면 그 상세, 날짜를 골랐으면 그날 정리, 아무것도 고르지 않았으면 날짜 미정 목록.
  왼쪽 경계를 끌면 너비가 바뀐다 (두 번 누르면 처음 너비로). 달력 자리만 남기고 넓힐 수 있고,
  최소 너비보다 좁게 끌면 칸이 마우스를 따라 밀려 나가고, 절반 넘게 밀어 낸 채 놓으면 접힌다. 다시 펴는 버튼은 달력 머리 줄에 있다.
-->
<script lang="ts">
  import { fly } from "svelte/transition";
  import { CALENDAR_MIN_PX, PANEL_WIDTH, ui } from "$lib/state/ui.svelte";
  import DayPanel from "./DayPanel.svelte";
  import InboxPanel from "./InboxPanel.svelte";
  import TaskDetail from "./TaskDetail.svelte";

  let aside: HTMLElement | undefined = $state();
  /** 끌기 시작할 때의 너비. 끌어서 접은 뒤 다시 펴면 이 너비로 열린다 */
  let widthAtStart = 0;

  function startResize(e: PointerEvent) {
    if (e.button !== 0 || !(e.currentTarget instanceof HTMLElement)) return;
    e.preventDefault(); // 끄는 동안 글자가 선택되지 않게
    // 포인터를 붙잡아 두면 손잡이 밖으로 나가도 계속 따라오고, 단추를 떼면 저절로 풀린다.
    e.currentTarget.setPointerCapture(e.pointerId);
    widthAtStart = ui.panelWidth;
  }

  /** 달력 자리를 남기고 넓힐 수 있는 끝 */
  const maxWidth = () => (aside?.parentElement?.clientWidth ?? 0) - CALENDAR_MIN_PX;

  function resize(e: PointerEvent) {
    if (!aside || !ui.panelOpen || !(e.currentTarget instanceof HTMLElement) || !e.currentTarget.hasPointerCapture(e.pointerId)) return;
    // 칸 오른쪽 끝은 본 카드의 오른쪽 끝이다 (칸이 밀려 나가는 동안 aside 의 오른쪽은 카드 밖으로 나간다)
    const right = aside.parentElement?.getBoundingClientRect().right ?? 0;
    const width = right - e.clientX;
    // 최소보다 좁게 끌면 칸은 최소 너비 그대로 마우스를 따라 오른쪽으로 밀려 나간다
    ui.panelPeek = width < PANEL_WIDTH.min ? Math.max(0, width) : null;
    ui.setPanelWidth(Math.min(width, maxWidth()), false);
  }

  /** 손을 떼면: 반쯤 밀어 냈으면 접고, 아니면 최소 너비로 돌아온다 */
  function endResize() {
    ui.savePanelWidth();
    if (ui.panelPeek === null) return;
    const collapse = ui.panelPeek < PANEL_WIDTH.collapseAt;
    ui.panelPeek = null;
    if (collapse) ui.collapsePanel(widthAtStart);
  }

  function resizeByKey(e: KeyboardEvent) {
    const direction = e.key === "ArrowLeft" ? 1 : e.key === "ArrowRight" ? -1 : 0;
    if (direction) ui.setPanelWidth(Math.min(ui.panelWidth + direction * PANEL_WIDTH.step, maxWidth()));
  }
</script>

<!-- data-keep-selection: 이 안을 누르는 것은 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
<aside class="inspector" data-keep-selection bind:this={aside}>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    class="resizer"
    role="separator"
    aria-orientation="vertical"
    aria-label="오른쪽 칸 너비"
    aria-valuenow={ui.panelWidth}
    aria-valuemin={PANEL_WIDTH.min}
    aria-valuemax={PANEL_WIDTH.max}
    title="끌어서 너비 조절 (두 번 누르면 처음 너비)"
    tabindex="0"
    onpointerdown={startResize}
    onpointermove={resize}
    onlostpointercapture={endResize}
    ondblclick={() => ui.setPanelWidth(PANEL_WIDTH.initial)}
    onkeydown={resizeByKey}
  ></div>
  <!-- 목록에서 상세로 가면 상세가 오른쪽에서, 돌아오면 목록이 왼쪽에서 들어온다. 업무끼리, 그날 정리와 날짜 미정끼리는 바로 바뀐다 -->
  {#if ui.task}
    <div class="pane" in:fly={{ x: 16, duration: 240 }}>
      <!-- 다른 업무로 바뀌면 칸을 새로 만든다. 고치던 글이 다음 업무로 넘어가지 않게 한다 -->
      {#key ui.task.id}
        <TaskDetail task={ui.task} />
      {/key}
    </div>
  {:else}
    <div class="pane" in:fly={{ x: -16, duration: 240 }}>
      {#if ui.day}
        <DayPanel day={ui.day} />
      {:else}
        <InboxPanel />
      {/if}
    </div>
  {/if}
</aside>

<style>
  /* 너비는 본 창이 정한다(--panel-px). 접고 펴는 동안 칸 자리보다 넓어도 그대로 두고 넘친 부분은 본 카드가 가린다 */
  .inspector {
    position: relative;
    display: flex;
    flex-direction: column;
    width: var(--panel-px);
    min-width: 0;
    min-height: 0;
    border-left: 1px solid var(--line);
    /* 안의 화면이 칸 너비에 맞춰 모양을 바꿀 수 있게 한다 (TaskDetail 의 좁은 모양) */
    container: inspector / inline-size;
  }
  /* 왼쪽 경계에 걸친 손잡이. 평소엔 보이지 않고, 올리거나 끄는 동안 경계선이 강조색으로 바뀐다 */
  .resizer {
    position: absolute;
    top: 0;
    bottom: 0;
    left: -5px;
    z-index: 2;
    width: 9px;
    cursor: col-resize;
    touch-action: none;
  }
  .resizer::after {
    content: "";
    position: absolute;
    top: 0;
    bottom: 0;
    left: 3px;
    width: 2px;
    background: var(--ac);
    opacity: 0;
    transition: opacity 0.12s;
  }
  .resizer:hover::after,
  .resizer:active::after,
  .resizer:focus-visible::after {
    opacity: 1;
  }
  .resizer:focus-visible {
    outline: 0;
  }

  /* 세 화면을 감싸는 칸. 들어올 때 미끄러지는 것은 이 칸이고, 높이는 칸 전체를 그대로 물려준다 */
  .pane {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  /* 세 화면이 함께 쓰는 틀: 머리 줄, 스크롤되는 목록, 목록의 한 줄, 비었을 때의 글 */
  .inspector :global(.panel-head) {
    flex: none;
    display: flex;
    align-items: center;
    gap: 10px;
    height: 88px;
    padding: 0 14px 0 26px;
  }
  /* 뒤로 버튼이 맨 앞에 오는 머리 줄(상세)은 왼쪽을 덜 띄운다 */
  .inspector :global(.panel-head.back) {
    padding-left: 14px;
  }
  .inspector :global(.panel-head b) {
    font-size: 19px;
    font-weight: 700;
  }
  .inspector :global(.panel-head > span) {
    color: var(--tx-3);
    font-size: 14px;
  }
  .inspector :global(.panel-head .spacer) {
    margin-left: auto;
  }
  /* position: 지워져 흐려지는 줄은 제자리에 떠 있는 동안(position: absolute) 이 목록 안에서 스크롤되고 잘려야 머리 줄 위로 올라오지 않는다 */
  .inspector :global(.panel-list) {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 0 14px 18px;
  }
  /* 줄(TaskRow)을 감싸 움직이는 칸. 줄마다 바탕이 있어서 서로 붙지 않게 띄운다.
     띄움을 줄 대신 이 칸에 두어야 지워져 흐려지는 동안(제자리에 떠 있는 동안)에도 줄이 밀리지 않는다 */
  .inspector :global(.panel-item) {
    margin-block: 4px;
  }
  .inspector :global(.panel-empty) {
    padding: 36px 12px;
    color: var(--tx-3);
    text-align: center;
  }
</style>
