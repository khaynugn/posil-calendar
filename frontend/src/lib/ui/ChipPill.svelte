<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    /** 색상 각도. 없으면 회색 */
    hue?: number;
    /** 노란 칩 (우선순위 「보통」). 노랑은 같은 밝기에서 탁해 보여서 따로 맞춘 색을 쓴다 */
    yellow?: boolean;
    children: Snippet;
  }
  let { hue, yellow = false, children }: Props = $props();
</script>

<span class="chip" class:hue-soft={hue !== undefined && !yellow} class:yellow class:plain={hue === undefined && !yellow} style:--h={hue}>
  {@render children()}
</span>

<style>
  /*
    글자가 칩의 세로 정가운데에 오려면 칩 높이와 글자 높이가 둘 다 홀수이거나 둘 다 짝수여야 한다.
    12.5px 글자는 숫자가 9줄, 한글이 11줄로 그려져서 높이를 홀수로 둔다 (짝수면 위가 1px 좁다).
    줄 높이를 정수로 적어 두는 것은 1.55 배 같은 소수 줄 높이가 반올림되면서 글자가 1px 밀리지 않게 하려는 것이다.
  */
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    flex: none;
    height: 25px;
    padding: 0 10px;
    border-radius: 99px;
    font-size: 12.5px;
    font-weight: 500;
    line-height: 17px;
    white-space: nowrap;
  }
  .plain {
    background: var(--fill);
    color: var(--tx-2);
  }
  .yellow {
    background: var(--yellow-soft);
    color: var(--yellow-tx);
  }
</style>
