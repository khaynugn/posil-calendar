<!--
  할 일 추가 입력 칸. 달력 머리 줄과 빠른 입력 창이 함께 쓴다.
  한 줄에 적은 글을 풀어(기간 · 우선순위 · 칩) 아래에 미리 보여 주고, Enter 로 저장한다.
  오른쪽 버튼으로 날짜 · 마감일 · 우선순위 · 업무/일정을 바로 고를 수도 있다. 글에 적은 값이 버튼으로 고른 값보다 먼저다.
  하루짜리가 기본이라 처음엔 「날짜」 버튼만 있고, 날짜를 고른 뒤에야 「+ 마감」이 나타난다.
  마감일을 직접 고르기 전에는 마감일이 시작일을 따라간다.
-->
<script lang="ts">
  import { Kind, Priority, type Task } from "$lib/api";
  import { diffDays, md, mdw, weekdayName, type ISODate } from "$lib/core/dates";
  import { parseQuick } from "$lib/core/parseQuick";
  import { editedRange, type DateRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import ChipPill from "$lib/ui/ChipPill.svelte";
  import DatePicker from "$lib/ui/DatePicker.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import PriorityChip from "$lib/ui/PriorityChip.svelte";
  import SpreadMenu from "$lib/ui/SpreadMenu.svelte";
  import { PRIORITY_OPTIONS } from "$lib/ui/priority";

  interface Props {
    /** inline: 달력 머리 줄에 놓이는 모양, window: 빠른 입력 창 안의 큰 모양 */
    variant?: "inline" | "window";
    /** 날짜 없이 적은 일정이 들어갈 날짜 (일정에는 날짜가 꼭 있어야 한다). 주지 않으면 오늘 */
    eventDay?: ISODate;
    /** 저장을 마친 뒤 불린다 */
    onadded?: (task: Task) => void;
  }
  let { variant = "inline", eventDay, onadded }: Props = $props();

  const PARSED_PRIORITY = { 1: Priority.PriorityHigh, 2: Priority.PriorityNormal, 3: Priority.PriorityLow } as const;
  const KIND_OPTIONS = [
    { value: Kind.KindTask, label: "업무", hue: 250 },
    { value: Kind.KindEvent, label: "일정", hue: 340 },
  ] as const;
  const EXAMPLE = "금요일까지 견적 비교 !높음 #구매";

  const DATE_FIELDS = [
    { field: "start", label: "날짜", title: "날짜 고르기" },
    { field: "due", label: "+ 마감", title: "마감일 고르기" },
  ] as const;
  type DateField = (typeof DATE_FIELDS)[number]["field"];
  const NO_DATES: DateRange = { start: "", due: "" };

  type Popover = DateField | "priority" | "kind";

  let text = $state("");
  let saving = $state(false);
  // 오른쪽 버튼으로 고른 값
  let picked = $state<DateRange>(NO_DATES);
  // 마감일을 직접 골랐는지. 고르기 전에는 시작일을 바꿀 때마다 마감일이 같은 날로 따라온다.
  let dueChosen = $state(false);
  let pickedPriority = $state(Priority.PriorityNormal);
  let kind = $state<Kind>(Kind.KindTask);
  let popover = $state<Popover | null>(null);
  let root: HTMLDivElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();

  const parsed = $derived(parseQuick(text, clock.today, prefs.weekFirst));
  const isEvent = $derived(kind === Kind.KindEvent);
  // 저장될 값: 글에 적은 것 → 버튼으로 고른 것 → (일정만) 보고 있던 날짜 순으로 고른다.
  const start = $derived(parsed.start || picked.start || (isEvent ? (eventDay ?? clock.today) : ""));
  const due = $derived(parsed.start ? parsed.due : picked.due || start);
  const priority = $derived(parsed.prio === 2 ? pickedPriority : PARSED_PRIORITY[parsed.prio]);

  const dayCount = $derived(start ? diffDays(start, due) + 1 : 0);
  const isEmpty = $derived(!parsed.title && !parsed.start && !picked.start && parsed.chips.length === 0);
  const kindOption = $derived(KIND_OPTIONS.find((o) => o.value === kind) ?? KIND_OPTIONS[0]);

  export function focus() {
    input?.focus();
  }

  /** 지난 글과 버튼으로 고른 값을 지운다 (빠른 입력 창이 다시 나타날 때). */
  export function reset() {
    text = "";
    clearPicks();
  }

  function clearPicks() {
    picked = NO_DATES;
    dueChosen = false;
    pickedPriority = Priority.PriorityNormal;
    popover = null;
  }

  /** 같은 버튼을 다시 누르면 닫힌다. */
  function toggle(which: Popover) {
    popover = popover === which ? null : which;
  }

  /** 팝업을 닫고, 글을 이어 쓸 수 있게 커서를 입력 칸에 돌려준다. */
  function closePopover() {
    popover = null;
    input?.focus();
  }

  /** 달력에서 날짜를 골랐을 때. 「지우기」(빈 글자)는 시작일 · 마감일을 함께 지운다. */
  function pickDate(field: DateField, value: ISODate | "") {
    picked = editedRange(field === "start" && !dueChosen ? NO_DATES : picked, field, value);
    // 마감일을 시작일과 같은 날로 고르면 하루짜리로 돌아간 것으로 친다 (「+ 마감」 버튼이 다시 보인다).
    dueChosen = picked.start !== picked.due && (dueChosen || field === "due");
    closePopover();
  }

  async function submit() {
    if (!parsed.title || saving) return;
    saving = true;
    const task = await actions.add({ kind, title: parsed.title, start, due, priority, chipNames: parsed.chips });
    saving = false;
    if (!task) return;
    toast.show(task.start ? `${mdw(task.start)}에 추가` : "날짜 미정에 추가");
    text = "";
    clearPicks();
    onadded?.(task);
  }

  function onkeydown(e: KeyboardEvent) {
    // 한글 조합 중의 Enter 는 글자 확정이므로 저장하지 않는다.
    if (e.key === "Enter" && !e.isComposing) submit();
  }

  /** 팝업과 그 버튼 바깥을 누르면 팝업을 닫는다. */
  function onWindowClick(e: MouseEvent) {
    if (!popover) return;
    const inside = e.target instanceof Element && e.target.closest("[data-popover-anchor]");
    if (!inside || !root?.contains(inside)) popover = null;
  }

  /** 팝업이 열려 있을 때의 Esc 는 팝업만 닫는다. 창의 다른 Esc 처리(상세 닫기 등)보다 먼저 받는다. */
  function onWindowKeydown(e: KeyboardEvent) {
    if (!popover || e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    closePopover();
  }
</script>

<svelte:window onclick={onWindowClick} onkeydowncapture={onWindowKeydown} />

<div class="quickadd {variant}" bind:this={root}>
  <div class="box">
    <label class="entry">
      <span class="plus"><Icon name="plus" size={16} /></span>
      <input bind:this={input} bind:value={text} {onkeydown} placeholder="할 일 추가" autocomplete="off" spellcheck="false" />
    </label>

    <!-- data-keep-selection: 팝업의 빈 곳을 누른 것을 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
    <div class="options" data-keep-selection>
      {#each DATE_FIELDS as { field, label, title } (field)}
        <!-- 마감일은 직접 고르기 전까지 시작일과 같으므로, 고른 것으로 치지 않는다 -->
        {@const value = field === "due" && !dueChosen ? "" : picked[field]}
        {#if field === "start" || picked.start}
        {#if field === "due" && dueChosen}<span class="tilde">~</span>{/if}
        <span class="anchor" data-popover-anchor>
          <button type="button" class="option" class:set={value !== ""} {title} onclick={() => toggle(field)}>
            {#if value}
              <ChipPill hue={285}>{md(value)} {weekdayName(value)}</ChipPill>
            {:else}
              {#if field === "start"}<Icon name="calendar" size={16} />{/if}{label}
            {/if}
          </button>
          {#if popover === field}
            <DatePicker
              label={title}
              {value}
              range={picked.start ? picked : undefined}
              clearable={field === "start"}
              today={clock.today}
              weekFirst={prefs.weekFirst}
              holidayName={(date) => data.holidayName(date)}
              onpick={(date) => pickDate(field, date)}
            />
          {/if}
        </span>
        {/if}
      {/each}

      <span class="anchor" data-popover-anchor>
        <button
          type="button"
          class="option"
          class:set={pickedPriority !== Priority.PriorityNormal}
          title="우선순위 고르기"
          onclick={() => toggle("priority")}
        >
          {#if pickedPriority === Priority.PriorityNormal}
            <Icon name="flag" size={16} /><span class="word">우선순위</span>
          {:else}
            <PriorityChip value={pickedPriority} />
          {/if}
        </button>
        {#if popover === "priority"}
          <SpreadMenu
            items={PRIORITY_OPTIONS}
            isSelected={(o) => o.value === pickedPriority}
            onpick={(o) => {
              pickedPriority = o.value;
              closePopover();
            }}
          >
            {#snippet children(o)}<PriorityChip value={o.value} />{/snippet}
          </SpreadMenu>
        {/if}
      </span>

      <span class="anchor" data-popover-anchor>
        <button type="button" class="option set kind" title="업무 · 일정 고르기" onclick={() => toggle("kind")}>
          <ChipPill hue={kindOption.hue}>{kindOption.label}</ChipPill>
        </button>
        {#if popover === "kind"}
          <SpreadMenu
            items={KIND_OPTIONS}
            isSelected={(o) => o.value === kind}
            onpick={(o) => {
              kind = o.value;
              closePopover();
            }}
          >
            {#snippet children(o)}<ChipPill hue={o.hue}>{o.label}</ChipPill>{/snippet}
          </SpreadMenu>
        {/if}
      </span>
    </div>
  </div>

  <div class="preview">
    {#if isEmpty}
      <span class="example">{EXAMPLE}</span>
    {:else}
      {#if start}
        <ChipPill hue={285}>{dayCount > 1 ? `${mdw(start)} ~ ${mdw(due)} · ${dayCount}일` : mdw(start)}</ChipPill>
      {:else}
        <ChipPill>날짜 미정</ChipPill>
      {/if}
      {#if priority !== Priority.PriorityNormal}<PriorityChip value={priority} plain />{/if}
      {#each parsed.chips as name (name)}
        {@const chip = data.findChip(name)}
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
    /* 너비를 재는 기준(container)이 되면 쌓임 맥락도 따로 생긴다. 팝업이 아래 미리 보기 말풍선보다 위에 오도록 순서를 준다. */
    position: relative;
    z-index: 7;
    display: flex;
    align-items: center;
    border: 2px solid transparent;
    container: quickadd / inline-size;
  }
  .entry {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 12px;
    height: 100%;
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

  /* 오른쪽 버튼: 기한 · 우선순위 · 업무/일정. 값을 고르면 버튼 자리에 칩으로 보인다 */
  .options {
    flex: none;
    display: flex;
    align-items: center;
    gap: 2px;
  }
  .anchor {
    position: relative;
    display: inline-flex;
  }
  .option {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 30px;
    padding: 0 9px;
    border-radius: 9px;
    font-size: 13px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .option:hover {
    background: rgb(0 0 0 / 0.05);
  }
  .option.set {
    padding: 0 3px;
  }
  .tilde {
    font-size: 13px;
    color: var(--tx-3);
  }
  .kind :global(.chip) {
    height: 30px;
    padding: 0 13px;
  }
  /* 칸이 좁으면 글자를 빼고 아이콘만 둔다 (설명은 버튼에 마우스를 올리면 뜬다) */
  @container quickadd (max-width: 440px) {
    .word {
      display: none;
    }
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
