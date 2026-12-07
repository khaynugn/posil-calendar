<!--
  삭제 확인 팝업. 상세를 열어 둔 채 Delete 키를 누르면 뜬다 (MainWindow).
  브라우저의 <dialog> 를 모달로 띄워서 뒤 화면을 막고, Tab 이 팝업 안에서만 돌고, Esc 로 닫힌다.
  Windows 탐색기처럼 삭제 단추에 커서를 두어 Enter 로 바로 지울 수 있다.
  반복 날짜면 지울 범위(이 날만 · 이 날부터 · 모든 반복)를 단추로 고른다.
-->
<script lang="ts">
  import type { DeleteScope, Task } from "$lib/api";
  import { actions } from "$lib/state/actions";

  interface Props {
    task: Task;
    onclose: () => void;
  }
  let { task, onclose }: Props = $props();

  const SCOPES: { scope: DeleteScope; label: string }[] = [
    { scope: "one", label: "이 날만" },
    { scope: "following", label: "이 날부터" },
    { scope: "all", label: "모든 반복" },
  ];

  function show(node: HTMLDialogElement) {
    node.showModal();
  }

  /** 닫으면 부모가 task 를 내려놓으므로, 지울 업무를 먼저 잡아 둔다 */
  function remove(scope: DeleteScope = "one") {
    const target = task;
    onclose();
    actions.remove(target, scope);
  }

  /** 팝업 안의 키는 창의 단축키(Esc 로 상세 닫기 등)까지 가지 않게 막는다. Esc 로 닫는 것은 <dialog> 가 한다 */
  function onkeydown(e: KeyboardEvent) {
    e.stopPropagation();
  }

  /** 바깥(뒤 흐림)을 누르면 닫는다. 팝업 안을 누르면 target 이 안쪽 요소다 */
  function onclick(e: MouseEvent) {
    if (e.target === e.currentTarget) onclose();
  }
</script>

<!-- data-keep-selection: 팝업을 누르는 것은 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
<dialog use:show class="delete-dialog" aria-labelledby="delete-title" data-keep-selection {onkeydown} {onclick} oncancel={onclose}>
  <div class="box">
    <h2 id="delete-title">삭제할까요?</h2>
    <p class="title">{task.title}</p>
    <p class="hint">
      {task.seriesId ? "반복 일정입니다. 지울 범위를 고르세요. 되돌릴 수 없습니다." : "체크리스트와 메모도 함께 지워지며 되돌릴 수 없습니다."}
    </p>
    <div class="actions">
      <button type="button" class="cancel" onclick={onclose}>취소</button>
      {#if task.seriesId}
        {#each SCOPES as s, i (s.scope)}
          <!-- svelte-ignore a11y_autofocus -->
          <button type="button" class="danger" autofocus={i === 0} onclick={() => remove(s.scope)}>{s.label}</button>
        {/each}
      {:else}
        <!-- svelte-ignore a11y_autofocus -->
        <button type="button" class="danger" autofocus onclick={() => remove()}>삭제</button>
      {/if}
    </div>
  </div>
</dialog>

<style>
  .delete-dialog {
    width: min(380px, calc(100vw - 40px));
    padding: 0;
    border: 0;
    border-radius: var(--r-lg);
    background: var(--surface);
    box-shadow: var(--shadow-pop);
    color: var(--tx);
  }
  .delete-dialog::backdrop {
    background: rgb(20 20 40 / 0.28);
  }
  .box {
    padding: 22px 22px 18px;
  }
  h2 {
    margin: 0 0 10px;
    font-size: 16px;
    line-height: 22px;
    font-weight: 700;
  }
  .title {
    margin: 0 0 6px;
    font-size: 14px;
    line-height: 20px;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .hint {
    margin: 0 0 20px;
    font-size: 13px;
    line-height: 19px;
    color: var(--tx-2);
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  button {
    height: 36px;
    padding: 0 14px;
    border-radius: var(--r-sm);
    font-size: 13.5px;
    line-height: 20px;
    font-weight: 600;
    white-space: nowrap;
  }
  .cancel {
    margin-right: auto;
    background: var(--fill);
    color: var(--tx-2);
  }
  .cancel:hover {
    background: var(--fill-strong);
  }
  .danger {
    background: var(--red);
    color: #fff;
  }
  .danger:hover {
    filter: brightness(0.94);
  }
  button:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 2px;
  }
</style>
