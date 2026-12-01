<!-- 왼쪽 메뉴: 화면 이동과 칩 목록 -->
<script lang="ts">
  import { Kind, Status } from "$lib/api";
  import { data } from "$lib/state/data.svelte";
  import Icon from "$lib/ui/Icon.svelte";

  // 칩마다 아직 끝나지 않은 업무 수
  const openCount = $derived.by(() => {
    const counts = new Map<number, number>();
    for (const task of data.tasks) {
      if (task.kind !== Kind.KindTask || task.status === Status.StatusDone) continue;
      for (const id of task.chipIds) counts.set(id, (counts.get(id) ?? 0) + 1);
    }
    return counts;
  });
</script>

<nav class="side">
  <div class="item on"><span class="tile hue-soft" style:--h={250}><Icon name="calendar" size={16} /></span>달력</div>

  <div class="label">칩</div>
  {#each data.chips as chip (chip.id)}
    <div class="item">
      <i class="dot hue-dot" style:--h={chip.hue}></i>{chip.name}
      <span class="count">{openCount.get(chip.id) ?? ""}</span>
    </div>
  {/each}
</nav>

<style>
  .side {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-height: 0;
    padding: 6px 14px 0;
    overflow: auto;
  }
  .item {
    flex: none;
    display: flex;
    align-items: center;
    gap: 12px;
    height: 42px;
    padding: 0 12px 0 9px;
    border-radius: var(--r-md);
    color: #3d4350;
  }
  .item.on {
    background: var(--surface);
    color: var(--tx);
    font-weight: 600;
    box-shadow: 0 0 0 1px rgb(0 0 0 / 0.04), 0 2px 6px rgb(40 40 90 / 0.06);
  }
  .tile {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: var(--r-sm);
  }
  .label {
    margin: 22px 0 4px 12px;
    font-size: 12.5px;
    color: var(--tx-2);
  }
  .dot {
    flex: none;
    width: 10px;
    height: 10px;
    margin: 0 8px;
    border-radius: 50%;
  }
  .count {
    margin-left: auto;
    font-size: 12.5px;
    color: var(--tx-2);
  }
</style>
