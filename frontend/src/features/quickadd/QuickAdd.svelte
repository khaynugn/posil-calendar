<!--
  할 일 추가 입력 칸. 달력 머리 줄과 빠른 입력 창이 함께 쓴다.
  한 줄에 적은 글을 풀어(기한 · 우선순위 · 칩) 아래에 미리 보여 주고, Enter 로 저장한다.
-->
<script lang="ts">
  import { api, Kind, Priority } from "$lib/api";
  import { chipKey } from "$lib/core/chips";
  import { diffDays, mdw } from "$lib/core/dates";
  import { parseQuick } from "$lib/core/parseQuick";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import ChipPill from "$lib/ui/ChipPill.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import { nextChipHue } from "$lib/ui/palette";

  interface Props {
    /** inline: 달력 머리 줄에 놓이는 모양, window: 빠른 입력 창 안의 큰 모양 */
    variant?: "inline" | "window";
    /** 저장을 마친 뒤 불린다 */
    onadded?: () => void;
  }
  let { variant = "inline", onadded }: Props = $props();

  const PRIORITY = { 1: Priority.PriorityHigh, 2: Priority.PriorityNormal, 3: Priority.PriorityLow } as const;
  const EXAMPLE = "금요일까지 견적 비교 !높음 #구매";

  let text = $state("");
  let saving = $state(false);
  let input: HTMLInputElement | undefined = $state();

  const parsed = $derived(parseQuick(text, clock.today, prefs.weekFirst));
  const dayCount = $derived(parsed.start ? diffDays(parsed.start, parsed.due) + 1 : 0);
  const isEmpty = $derived(!parsed.title && !parsed.start && parsed.chips.length === 0);

  const findChip = (name: string) => data.chips.find((c) => chipKey(c.name) === chipKey(name));

  export function focus() {
    input?.focus();
  }

  export function reset() {
    text = "";
  }

  async function submit() {
    if (!parsed.title || saving) return;
    saving = true;
    try {
      const chipIds: number[] = [];
      let created = 0;
      for (const name of parsed.chips) {
        // 없는 칩은 그 자리에서 만든다. 한 번에 여러 개를 만들 때 색이 겹치지 않게 순서대로 고른다.
        const chip = findChip(name) ?? (await api.chips.ensure(name, nextChipHue(data.chips.length + created++)));
        chipIds.push(chip.id);
      }
      await api.tasks.create({
        kind: Kind.KindTask,
        title: parsed.title,
        start: parsed.start,
        due: parsed.due,
        time: "",
        priority: PRIORITY[parsed.prio],
        chipIds,
      });
      toast.show(parsed.start ? `${mdw(parsed.start)}에 추가` : "날짜 미정에 추가");
      text = "";
      onadded?.();
    } catch (e) {
      toast.error(e);
    } finally {
      saving = false;
    }
  }

  function onkeydown(e: KeyboardEvent) {
    // 한글 조합 중의 Enter 는 글자 확정이므로 저장하지 않는다.
    if (e.key === "Enter" && !e.isComposing) submit();
  }
</script>

<div class="quickadd {variant}">
  <label class="box">
    <span class="plus"><Icon name="plus" size={16} /></span>
    <input bind:this={input} bind:value={text} {onkeydown} placeholder="할 일 추가" autocomplete="off" spellcheck="false" />
  </label>

  <div class="preview">
    {#if isEmpty}
      <span class="example">{EXAMPLE}</span>
    {:else}
      {#if parsed.start}
        <ChipPill hue={285}>{dayCount > 1 ? `${mdw(parsed.start)} ~ ${mdw(parsed.due)} · ${dayCount}일` : mdw(parsed.start)}</ChipPill>
      {:else}
        <ChipPill>날짜 미정</ChipPill>
      {/if}
      {#if parsed.prio === 1}<ChipPill hue={22}>높음</ChipPill>{/if}
      {#if parsed.prio === 3}<ChipPill hue={230}>낮음</ChipPill>{/if}
      {#each parsed.chips as name (name)}
        {@const chip = findChip(name)}
        <ChipPill hue={chip?.hue}>{chip?.name ?? `#${name}`}</ChipPill>
      {/each}
    {/if}
  </div>
</div>

<style>
  .quickadd {
    position: relative;
    flex: 1;
    min-width: 0;
  }
  .box {
    display: flex;
    align-items: center;
    gap: 12px;
    border: 2px solid transparent;
    cursor: text;
  }
  .plus {
    flex: none;
    display: grid;
    place-items: center;
    border-radius: 50%;
  }
  input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: none;
  }
  input::placeholder {
    color: var(--tx-3);
  }
  .preview {
    align-items: center;
    gap: 8px;
    font-size: 13.5px;
    color: var(--tx-3);
    white-space: nowrap;
  }

  /* 달력 머리 줄: 평소엔 옅은 칸, 커서가 들어오면 그라데이션 테두리. 미리 보기는 아래에 말풍선으로 뜬다 */
  .inline .box {
    height: 48px;
    padding: 0 7px 0 8px;
    border-radius: 15px;
    background: var(--fill);
  }
  .inline .box:focus-within {
    background:
      linear-gradient(#fff, #fff) padding-box,
      var(--ring) border-box;
    box-shadow:
      0 0 0 5px oklch(0.93 0.045 285 / 0.75),
      0 12px 30px oklch(0.6 0.16 285 / 0.18);
  }
  .inline .plus {
    width: 28px;
    height: 28px;
    background: var(--ac-soft);
    color: var(--ac);
  }
  .inline .box:focus-within .plus {
    background: var(--ring);
    color: #fff;
  }
  .inline input {
    font-size: 15px;
  }
  .inline .preview {
    display: none;
    position: absolute;
    left: 0;
    top: calc(100% + 8px);
    z-index: 6;
    height: 46px;
    padding: 0 13px;
    border-radius: 14px;
    background: var(--surface);
    box-shadow: var(--shadow-pop);
  }
  .inline:focus-within .preview {
    display: flex;
  }

  /* 빠른 입력 창: 테두리는 창이 두르므로 칸 자체는 꾸미지 않고 글자를 키운다 */
  .window .box {
    height: 64px;
    padding: 0 9px 0 10px;
  }
  .window .plus {
    width: 34px;
    height: 34px;
    background: var(--ring);
    color: #fff;
  }
  .window input {
    font-size: 19px;
  }
  .window .preview {
    display: flex;
    height: 52px;
    padding: 0 14px;
    border-top: 1px solid rgb(0 0 0 / 0.07);
    color: var(--tx-2);
  }
</style>
