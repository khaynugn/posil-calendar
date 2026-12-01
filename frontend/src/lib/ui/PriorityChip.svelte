<!-- 우선순위를 깃발과 색으로 보여 주는 칩 -->
<script lang="ts">
  import type { Priority } from "$lib/api";
  import ChipPill from "./ChipPill.svelte";
  import Icon from "./Icon.svelte";
  import { priorityOption } from "./priority";

  interface Props {
    value: Priority;
    /** 깃발을 빼고 글자만 */
    plain?: boolean;
  }
  let { value, plain = false }: Props = $props();

  const option = $derived(priorityOption(value));
</script>

<ChipPill hue={option.hue} yellow={option.hue === undefined}>
  {#if !plain}<Icon name="flag" size={13} />{/if}{option.label}
</ChipPill>
