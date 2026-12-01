<!-- 날짜를 고르지 않았을 때: 날짜 미정 업무 목록. 달력의 막대를 여기로 끌어다 놓으면 날짜가 지워진다 -->
<script lang="ts">
  import { undatedTasks, withChip } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { data } from "$lib/state/data.svelte";
  import { drag } from "$lib/state/drag.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import { inboxDrop } from "./inboxDrop";
  import TaskRow from "./TaskRow.svelte";

  const tasks = $derived(undatedTasks(withChip(data.tasks, ui.chipId)));
</script>

<header class="panel-head">
  <b>날짜 미정</b>
  <span>{tasks.length}</span>
  <span class="spacer"></span>
  <IconButton icon="plus" title="날짜 없이 추가" onclick={() => actions.createAt("")} />
</header>

<div class="panel-list" class:over={drag.overInbox} use:inboxDrop>
  {#each tasks as task (task.id)}
    <TaskRow {task} />
  {:else}
    <div class="panel-empty">날짜 미정 업무 없음</div>
  {/each}
</div>

<style>
  .over {
    background: var(--ac-soft);
  }
</style>
