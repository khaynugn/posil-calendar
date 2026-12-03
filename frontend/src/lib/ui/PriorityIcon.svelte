<!--
  우선순위를 막대 세 개로 보여 준다. 칠한 막대 수가 단계다 (높음 3, 보통 2, 낮음 1). 나머지 막대는 옅게 남긴다.
  색은 둘레 글자색을 따른다. 아직 고르지 않은 자리(빠른 입력의 「우선순위」 버튼 등)는 선 아이콘 priority 를 쓴다.
-->
<script lang="ts">
  import { Priority } from "$lib/api";

  interface Props {
    value: Priority;
    size?: number;
  }
  let { value, size = 16 }: Props = $props();

  /** 막대 [x, y, 높이]. 너비는 모두 4 */
  const BARS = [
    [4, 14, 6],
    [10, 9, 11],
    [16, 4, 16],
  ] as const;
  const LEVEL: Record<Priority, number> = { [Priority.$zero]: 0, [Priority.PriorityHigh]: 3, [Priority.PriorityNormal]: 2, [Priority.PriorityLow]: 1 };
  const level = $derived(LEVEL[value] ?? 0);
</script>

<svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
  {#each BARS as [x, y, height], i (i)}
    <rect {x} {y} width="4" {height} rx="1.3" fill="currentColor" opacity={i < level ? 1 : 0.25} />
  {/each}
</svg>

<style>
  svg {
    flex: none;
    display: block;
  }
</style>
