<!-- 날짜를 고르지 않았을 때: 날짜 미정 업무 목록. 달력의 막대를 여기로 끌어다 놓으면 날짜가 지워진다 -->
<script lang="ts">
  import { flip } from "svelte/animate";
  import { fade } from "svelte/transition";
  import { undatedTasks, filterTasks } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import { inboxDrop } from "./inboxDrop";
  import TaskRow from "./TaskRow.svelte";

  const tasks = $derived(undatedTasks(filterTasks(data.tasks, ui)));
</script>

<header class="panel-head">
  <b>날짜 미정</b>
  <span>{tasks.length}</span>
  <span class="spacer"></span>
  <IconButton icon="plus" title="날짜 없이 추가" onclick={() => actions.createAt("")} />
</header>

<div class="panel-list" class:over={drag.overInbox} use:inboxDrop>
  <!-- 완료하거나 지운 줄은 흐려지며 빠지고, 남은 줄은 제자리로 미끄러진다. 새 줄은 흐린 데서 또렷해진다 -->
  {#each tasks as task (task.id)}
    <div class="panel-item" animate:flip={{ duration: 240 }} in:fade={{ duration: 240 }} out:fade={{ duration: 160 }}><TaskRow {task} /></div>
  {:else}
    <div class="panel-empty">날짜 미정 업무 없음</div>
  {/each}
</div>

<style>
  .over {
    background: var(--ac-soft);
  }
</style>
