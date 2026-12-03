<!-- 우선순위를 막대와 색으로 보여 주는 칩 -->
<script lang="ts">
  import type { Priority } from "$lib/api";
  import ChipPill from "./ChipPill.svelte";
  import PriorityIcon from "./PriorityIcon.svelte";
  import { priorityOption } from "./priority";

  interface Props {
    value: Priority;
    /** 막대를 빼고 글자만 */
    plain?: boolean;
  }
  let { value, plain = false }: Props = $props();

  const option = $derived(priorityOption(value));
</script>

<ChipPill hue={option.hue} yellow={option.hue === undefined}>
  {#if !plain}<PriorityIcon {value} size={13} />{/if}{option.label}
</ChipPill>
