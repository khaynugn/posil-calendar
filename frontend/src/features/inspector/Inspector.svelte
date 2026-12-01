<!--
  달력 오른쪽 칸. 보여 주는 것은 세 가지 중 하나다.
  업무를 열었으면 그 상세, 날짜를 골랐으면 그날 정리, 아무것도 고르지 않았으면 날짜 미정 목록.
-->
<script lang="ts">
  import { ui } from "$lib/state/ui.svelte";
  import DayPanel from "./DayPanel.svelte";
  import InboxPanel from "./InboxPanel.svelte";
  import TaskDetail from "./TaskDetail.svelte";
</script>

<!-- data-keep-selection: 이 안을 누르는 것은 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
<aside class="inspector" data-keep-selection>
  {#if ui.task}
    <!-- 다른 업무로 바뀌면 칸을 새로 만든다. 고치던 글이 다음 업무로 넘어가지 않게 한다 -->
    {#key ui.task.id}
      <TaskDetail task={ui.task} />
    {/key}
  {:else if ui.day}
    <DayPanel day={ui.day} />
  {:else}
    <InboxPanel />
  {/if}
</aside>

<style>
  .inspector {
    position: relative;
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    border-left: 1px solid var(--line);
  }

  /* 세 화면이 함께 쓰는 틀: 머리 줄, 스크롤되는 목록, 비었을 때의 글 */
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
  .inspector :global(.panel-list) {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 0 14px 18px;
  }
  .inspector :global(.panel-empty) {
    padding: 36px 12px;
    color: var(--tx-3);
    text-align: center;
  }
</style>
