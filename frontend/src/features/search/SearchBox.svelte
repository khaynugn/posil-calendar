<!-- 제목 줄의 검색 칸. 제목으로 업무를 찾고, 고르면 그 날짜로 가서 상세를 연다 (Ctrl K, Mac 은 Cmd K) -->
<script lang="ts">
  import { type Task } from "$lib/api";
  import { MOD, primaryOnly } from "$lib/core/platform";
  import { searchItems } from "$lib/core/repeat";
  import { periodLabel, searchTasks } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";

  let query = $state("");
  let input: HTMLInputElement | undefined = $state();

  // 반복은 하나에 한 건(등록한 날짜, 지웠으면 남은 가장 이른 날짜)으로 찾는다 (repeat.ts searchItems)
  const items = $derived(searchItems(data.tasks, data.series, data.isOffDay));
  const results = $derived(searchTasks(items, query));

  function pick(task: Task) {
    query = "";
    input?.blur();
    // 반복 날짜는 열 때 예외 건이 된다 (actions.open)
    ui.showDay(task.start);
    actions.open(task);
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.isComposing) return;
    if (e.key === "Enter" && results[0]) pick(results[0]);
    // 찾는 말이 있을 때의 Esc 는 검색만 지운다. 창의 다른 Esc 처리(상세 닫기 등)로 넘어가지 않게 한다.
    if (e.key === "Escape" && query) {
      e.preventDefault();
      query = "";
    }
  }

  function onWindowKeydown(e: KeyboardEvent) {
    if (!primaryOnly(e) || e.key.toLowerCase() !== "k") return;
    e.preventDefault();
    input?.focus();
    input?.select();
  }
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div class="search">
  <label class="box">
    <Icon name="search" size={15} />
    <input bind:this={input} bind:value={query} {onkeydown} placeholder="검색" autocomplete="off" spellcheck="false" />
    <kbd>{MOD} K</kbd>
  </label>

  <!-- 결과는 찾는 말이 있고 커서가 이 안에 있을 때만 보인다 -->
  {#if query.trim()}
    <div class="results">
      {#each results as task (task.id)}
        <button type="button" class="result" title={task.title} onclick={() => pick(task)}>
          <span class="lead">
            <StatusIcon status={task.status} />
          </span>
          <span class="title">{task.title}</span>
          <span class="period">{periodLabel(task) || "날짜 미정"}</span>
        </button>
      {:else}
        <div class="empty">결과 없음</div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .search {
    position: relative;
    width: 360px;
  }
  .box {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 34px;
    padding: 0 12px;
    border-radius: 10px;
    background: var(--glass);
    color: var(--tx-2);
    cursor: text;
  }
  input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: none;
    color: var(--tx);
    font-size: 14px;
  }
  input::placeholder {
    color: var(--tx-3);
  }
  kbd {
    font: inherit;
    font-size: 12px;
  }

  .results {
    position: absolute;
    top: calc(100% + 8px);
    left: 0;
    right: 0;
    z-index: 15;
    padding: 6px;
    border-radius: 14px;
    background: var(--surface);
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.07),
      0 14px 40px rgb(16 24 40 / 0.16);
  }
  .search:not(:focus-within) .results {
    display: none;
  }
  .result {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    height: 46px;
    padding: 0 14px 0 8px;
    border-radius: var(--r-md);
    font-size: 14.5px;
    text-align: left;
  }
  .result:hover,
  .result:focus-visible {
    background: var(--fill);
    outline: 0;
  }
  .lead {
    flex: none;
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .period {
    flex: none;
    font-size: 13px;
    color: var(--tx-3);
  }
  .empty {
    padding: 36px 12px;
    color: var(--tx-3);
    text-align: center;
  }
</style>
