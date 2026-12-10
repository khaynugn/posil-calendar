<script lang="ts">
  import { Status } from "$lib/api";
  import Icon from "./Icon.svelte";

  interface Props {
    status: Status;
    size?: number;
  }
  let { status, size = 18 }: Props = $props();

  // 대기는 빈 동그라미, 나머지는 색을 채우고 흰 기호를 넣는다.
  const glyph = $derived(
    status === Status.StatusDone ? "check" : status === Status.StatusHold ? "pause" : status === Status.StatusDoing ? "play" : null,
  );
</script>

<span class="st {status}" style:width="{size}px" style:height="{size}px">
  {#if glyph}
    <!-- 재생 · 멈춤은 칠한 모양, 체크는 굵은 선. 멈춤 막대는 작으면 붙어 보여서 조금 크게 그린다 -->
    <Icon
      name={glyph}
      size={Math.round(size * (glyph === "pause" ? 0.64 : 0.58))}
      filled={glyph !== "check"}
      strokeWidth={glyph === "play" ? 2 : glyph === "pause" ? 0 : 3.4}
    />
  {/if}
</span>

<style>
  .st {
    flex: none;
    display: inline-grid;
    place-items: center;
    border-radius: 50%;
  }
  /* 흰색은 안쪽 기호에만 준다. 동그라미 자체는 주변 글자색을 물려받아야 달력 막대 안에서 테두리 색이 맞는다. */
  .st :global(svg) {
    color: #fff;
  }
  .todo {
    box-shadow: inset 0 0 0 var(--todo-ring-w, 1.8px) var(--todo-ring, var(--dot-plain));
  }
  .doing {
    background: var(--blue);
  }
  .hold {
    background: var(--amber);
  }
  .done {
    background: var(--green);
  }
</style>
