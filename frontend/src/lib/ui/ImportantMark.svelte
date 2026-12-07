<!--
  중요 표시: 붉은 동그라미 안에 흰 느낌표. 상태 동그라미(StatusIcon)와 같은 방식으로 그린다.
  on 이 거짓이면(빠른 입력 · 상세에서 아직 켜지 않은 자리) 둘레 글자색의 테두리 동그라미와 느낌표만 그린다.
-->
<script lang="ts">
  import Icon from "./Icon.svelte";

  interface Props {
    on?: boolean;
    size?: number;
  }
  let { on = true, size = 14 }: Props = $props();
</script>

<span class="mark" class:on style:width="{size}px" style:height="{size}px">
  <Icon name="bang" size={Math.round(size * 0.7)} strokeWidth={3.4} />
</span>

<style>
  .mark {
    flex: none;
    display: inline-grid;
    place-items: center;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.6px currentColor;
  }
  .on {
    background: var(--red);
    box-shadow: none;
    color: #fff;
  }
</style>
