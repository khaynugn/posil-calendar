<!--
  할 일 추가 입력 칸. 달력 머리 줄과 빠른 입력 창이 함께 쓴다.
  한 줄에 적은 글을 풀어(기간 · 우선순위 · 칩) 글에서 찾은 값만 아래에 미리 보여 주고, Enter 로 저장한다.
  아래 줄 단추로 날짜 · 마감일 · 시간 · 우선순위를 바로 고를 수도 있다. 글에 적은 값이 버튼으로 고른 값보다 먼저다.
  하루짜리가 기본이라 처음엔 「날짜」 버튼만 있고, 날짜가 정해진 뒤에야 「+ 마감」 · 「시간」이 나타난다.
  시간은 글에서 읽지 않고 버튼으로만 고른다 (「3시 방향 점검」 같은 제목을 시각으로 잘못 읽지 않게).
  시작 시각을 고르면 「~ 종료」 버튼이 나타난다. 하루짜리면 그날 끝나는 시각, 기간이면 마감일의 시각이다 (업무 상세와 같은 규칙).
  팝업(달력 · 우선순위)은 달력 머리 줄에서는 버튼 아래에 떠 있고, 빠른 입력 창에서는 입력 카드(.sheet) 아래의 투명한 자리에 따로 뜬다
  (창 밖으로는 띄울 수 없어서 흐름 안에 두고, QuickWindow 가 늘어난 높이에 창을 맞춘다).
  마감일을 직접 고르기 전에는 마감일이 시작일을 따라간다.
-->
<script lang="ts">
  import { Priority, type Task } from "$lib/api";
  import { diffDays, md, mdw, weekdayName, type ISODate } from "$lib/core/dates";
  import { parseQuick } from "$lib/core/parseQuick";
  import { editedRange, shiftedEndTime, type DateRange } from "$lib/core/tasks";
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
  import TimePicker from "$lib/ui/TimePicker.svelte";
  import { PRIORITY_OPTIONS } from "$lib/ui/priority";

  interface Props {
    /** inline: 달력 머리 줄에 놓이는 모양, window: 빠른 입력 창 안의 큰 모양 */
    variant?: "inline" | "window";
    /** 저장을 마친 뒤 불린다 */
    onadded?: (task: Task) => void;
  }
  let { variant = "inline", onadded }: Props = $props();

  const PARSED_PRIORITY = { 1: Priority.PriorityHigh, 2: Priority.PriorityNormal, 3: Priority.PriorityLow } as const;

  const DATE_FIELDS = [
    { field: "start", label: "날짜", title: "날짜 고르기" },
    { field: "due", label: "+ 마감", title: "마감일 고르기" },
  ] as const;
  type DateField = (typeof DATE_FIELDS)[number]["field"];
  const NO_DATES: DateRange = { start: "", due: "" };

  type Popover = DateField | "time" | "dueTime" | "priority";

  let text = $state("");
  let saving = $state(false);
  // 아래 줄 단추로 고른 값
  let picked = $state<DateRange>(NO_DATES);
  // 마감일을 직접 골랐는지. 고르기 전에는 시작일을 바꿀 때마다 마감일이 같은 날로 따라온다.
  let dueChosen = $state(false);
  // 버튼으로 고른 우선순위. 고르지 않았으면 null 이고 저장할 때 보통이 된다.
  // 「보통」도 직접 고르면 칩으로 보여야 해서 "고르지 않음"과 "보통을 고름"을 나눈다.
  let pickedPriority = $state<Priority | null>(null);
  // 버튼으로 고른 시작 시각 "HH:MM". 날짜가 없으면 저장하지 않는다.
  let pickedTime = $state("");
  // 버튼으로 고른 종료(마감) 시각. 시작 시각이 있어야 고를 수 있다.
  let pickedDueTime = $state("");
  let popover = $state<Popover | null>(null);
  let root: HTMLDivElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();

  const parsed = $derived(parseQuick(text, clock.today, prefs.weekFirst));
  // 저장될 값: 글에 적은 것 → 버튼으로 고른 것 순으로 고른다.
  const start = $derived(parsed.start || picked.start);
  const due = $derived(parsed.start ? parsed.due : picked.due || start);
  const priority = $derived(parsed.prio === 2 ? (pickedPriority ?? Priority.PriorityNormal) : PARSED_PRIORITY[parsed.prio]);
  const oneDay = $derived(start === due);
  // 저장될 종료 시각: 시작 시각이 없으면 없고, 하루짜리인데 시작보다 이르면(날짜를 하루로 줄인 경우) 뺀다. 서버도 같은 규칙으로 지운다.
  const dueTime = $derived(!start || !pickedTime || (oneDay && pickedDueTime < pickedTime) ? "" : pickedDueTime);

  /** 팝업을 카드 안에 펼칠지 (빠른 입력 창) */
  const docked = $derived(variant === "window");
  const dayCount = $derived(start ? diffDays(start, due) + 1 : 0);
  // 미리 보기 줄은 글에서 찾은 값이 있을 때만 둔다. 버튼으로 고른 값은 버튼 자리에 이미 보인다.
  const fromText = $derived(parsed.start !== "" || parsed.prio !== 2 || parsed.chips.length > 0);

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
    pickedPriority = null;
    pickedTime = "";
    pickedDueTime = "";
    popover = null;
  }

  /** 같은 버튼을 다시 누르면 닫힌다. */
  function toggle(which: Popover) {
    popover = popover === which ? null : which;
  }

  /** 빠른 입력 창에서 팝업이 창 양 끝에 붙지 않게 두는 여백(px). 그림자가 창 끝에서 잘리지 않을 만큼 */
  const DOCK_INSET = 8;

  /**
   * 빠른 입력 창: 입력 카드 아래에 펼친 팝업을 누른 단추 아래 가운데에 둔다 (달력 머리 줄의 떠 있는 팝업과 같은 자리).
   * 창 밖으로 나가지 않게 양 끝에서 멈춘다.
   */
  function dockUnder(node: HTMLElement, which: Popover) {
    const place = (current: Popover) => {
      const button = root?.querySelector<HTMLElement>(`[data-popover="${current}"]`);
      const popup = node.firstElementChild;
      if (!root || !button || !(popup instanceof HTMLElement)) return;
      const box = root.getBoundingClientRect();
      const at = button.getBoundingClientRect();
      const left = at.left + at.width / 2 - box.left - popup.offsetWidth / 2;
      node.style.paddingLeft = `${Math.max(DOCK_INSET, Math.min(left, box.width - popup.offsetWidth - DOCK_INSET))}px`;
    };
    place(which);
    return { update: place };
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
    const task = await actions.add({ title: parsed.title, start, due, time: start ? pickedTime : "", dueTime, priority, chipNames: parsed.chips });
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

{#snippet popup(which: Popover)}
  {#if which === "priority"}
    <SpreadMenu
      inline={docked}
      items={PRIORITY_OPTIONS}
      isSelected={(o) => o.value === pickedPriority}
      onpick={(o) => {
        // 고른 것을 다시 누르면 고르지 않은 상태로 돌아간다.
        pickedPriority = pickedPriority === o.value ? null : o.value;
        closePopover();
      }}
    >
      {#snippet children(o)}<PriorityChip value={o.value} />{/snippet}
    </SpreadMenu>
  {:else if which === "time"}
    <TimePicker
      inline={docked}
      value={pickedTime}
      onpick={(time) => {
        // 하루짜리면 종료 시각도 같은 길이만큼 함께 옮긴다. 시작 시각을 지우면 종료 시각도 지운다.
        pickedDueTime = !time ? "" : oneDay ? shiftedEndTime(pickedTime, pickedDueTime, time) : pickedDueTime;
        pickedTime = time;
        closePopover();
      }}
    />
  {:else if which === "dueTime"}
    <!-- 하루짜리면 시작 시각보다 이른 시각은 고를 수 없다 -->
    <TimePicker
      inline={docked}
      value={dueTime}
      min={oneDay ? pickedTime : ""}
      onpick={(time) => {
        pickedDueTime = time;
        closePopover();
      }}
    />
  {:else}
    <!--
      마감일은 직접 고르기 전까지 시작일과 같으므로, 고른 것으로 치지 않는다.
      「지우기」는 업무 상세와 같다: 날짜의 지우기는 날짜 미정, 마감의 지우기는 하루짜리로 되돌린다 (마감일을 시작일로).
    -->
    <DatePicker
      inline={docked}
      label={which === "start" ? "날짜 고르기" : "마감일 고르기"}
      value={which === "due" && !dueChosen ? "" : picked[which]}
      range={picked.start ? picked : undefined}
      clearable={which === "start" || dueChosen}
      min={which === "due" ? picked.start : ""}
      today={clock.today}
      weekFirst={prefs.weekFirst}
      holidayName={(date) => data.holidayName(date)}
      onpick={(date) => pickDate(which, which === "due" && date === "" ? picked.start : date)}
    />
  {/if}
{/snippet}

<div class="quickadd {variant}" bind:this={root}>
  <!-- 입력 카드: 빠른 입력 창에서는 입력 줄과 미리 보기 줄만 둥근 흰 카드로 감싼다 (팝업은 카드 밖) -->
  <div class="sheet">
    <div class="box">
      <label class="entry">
        <span class="plus"><Icon name="plus" size={16} /></span>
        <input bind:this={input} bind:value={text} {onkeydown} placeholder="할 일 추가" autocomplete="off" spellcheck="false" />
      </label>

      <!-- data-keep-selection: 팝업의 빈 곳을 누른 것을 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
      <div class="options" class:crowded={start !== ""} data-keep-selection>
        <!-- 앱 안(한 줄)에서 시작 · 끝을 둘 다 고르면 한 칸에 두 줄로 쌓는다 (.stack) -->
        <span class="pair" class:stack={!docked && dueChosen} class:hue-soft={!docked && dueChosen} style:--h={285}>
        {#each DATE_FIELDS as { field, label, title } (field)}
          <!-- 마감일은 직접 고르기 전까지 시작일과 같으므로, 고른 것으로 치지 않는다 -->
          {@const value = field === "due" && !dueChosen ? "" : picked[field]}
          {#if field === "start" || picked.start}
          {#if field === "due" && dueChosen}<span class="tilde">~</span>{/if}
          <span class="anchor" data-popover-anchor>
            <button type="button" class="option" class:set={value !== ""} class:open={popover === field} {title} data-popover={field} onclick={() => toggle(field)}>
              {#if value}
                <ChipPill hue={285}>{md(value)}<span class="weekday"> {weekdayName(value)}</span></ChipPill>
              {:else}
                {#if field === "start"}<Icon name="calendar" size={16} />{/if}{label}
              {/if}
            </button>
            {#if popover === field && !docked}{@render popup(field)}{/if}
          </span>
          {/if}
        {/each}
        </span>

        {#if start}
          <span class="pair" class:stack={!docked && dueTime !== ""} class:hue-soft={!docked && dueTime !== ""} style:--h={285}>
          <span class="anchor" data-popover-anchor>
            <button type="button" class="option" class:set={pickedTime !== ""} class:open={popover === "time"} title="시간 고르기" data-popover="time" onclick={() => toggle("time")}>
              {#if pickedTime}
                <ChipPill hue={285}>{pickedTime}</ChipPill>
              {:else}
                <Icon name="clock" size={16} /><span class="word">시간</span>
              {/if}
            </button>
            {#if popover === "time" && !docked}{@render popup("time")}{/if}
          </span>
          {#if pickedTime}
            <span class="tilde">~</span>
            <span class="anchor" data-popover-anchor>
              <button type="button" class="option" class:set={dueTime !== ""} class:open={popover === "dueTime"} title={oneDay ? "종료 시간 고르기" : "마감 시간 고르기"} data-popover="dueTime" onclick={() => toggle("dueTime")}>
                {#if dueTime}<ChipPill hue={285}>{dueTime}</ChipPill>{:else}종료{/if}
              </button>
              {#if popover === "dueTime" && !docked}{@render popup("dueTime")}{/if}
            </span>
          {/if}
          </span>
        {/if}

        <span class="anchor" data-popover-anchor>
          <button
            type="button"
            class="option"
            class:set={pickedPriority !== null}
            class:open={popover === "priority"}
            title="우선순위 고르기"
            data-popover="priority"
            onclick={() => toggle("priority")}
          >
            {#if pickedPriority === null}
              <Icon name="priority" size={16} /><span class="word">우선순위</span>
            {:else}
              <PriorityChip value={pickedPriority} />
            {/if}
          </button>
          {#if popover === "priority" && !docked}{@render popup("priority")}{/if}
        </span>
      </div>
    </div>

    {#if fromText}
      <div class="preview">
        {#if parsed.start}
          <ChipPill hue={285}>{dayCount > 1 ? `${mdw(start)} ~ ${mdw(due)} · ${dayCount}일` : mdw(start)}</ChipPill>
        {/if}
        {#if parsed.prio !== 2}<PriorityChip value={priority} plain />{/if}
        {#each parsed.chips as name (name)}
          {@const chip = data.findChip(name)}
          <ChipPill hue={chip?.hue}>{chip?.name ?? `#${name}`}</ChipPill>
        {/each}
      </div>
    {/if}
  </div>

  {#if docked && popover}
    <div class="drawer" data-popover-anchor use:dockUnder={popover}>{@render popup(popover)}</div>
  {/if}
</div>

<style>
  .quickadd {
    position: relative;
    flex: 1;
    min-width: 0;
  }
  /*
    빠른 입력 창은 두 줄: 위는 입력 칸, 아래는 기한 · 시간 · 우선순위 단추. 값을 다 골라도 입력 칸이 좁아지지 않는다.
    + 동그라미는 왼쪽 칸에서 두 줄의 세로 가운데에 둔다. 입력 칸과 단추 줄은 오른쪽 칸에 같은 왼쪽 선으로 쌓는다.
    달력 머리 줄(.inline)은 한 줄: 같은 칸 나누기에 단추 줄을 오른쪽 셋째 칸으로 옮긴다.
  */
  .box {
    /* 너비를 재는 기준(container)이 되면 쌓임 맥락도 따로 생긴다. 팝업이 아래 미리 보기 말풍선보다 위에 오도록 순서를 준다. */
    position: relative;
    z-index: 7;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    gap: 2px 12px;
    border: 2px solid transparent;
    container: quickadd / inline-size;
  }
  /* label 은 + 를 눌러도 입력 칸에 커서가 가게 하려고 둔다. 칸 나누기에는 끼지 않는다 */
  .entry {
    display: contents;
  }
  .plus {
    grid-row: 1 / span 2;
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: 50%;
  }
  input {
    grid-column: 2;
    min-width: 0;
    height: 30px;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
  }
  input::placeholder {
    color: var(--tx-3);
  }

  /* 아래 줄 단추: 기한 · 시간 · 우선순위. 값을 고르면 버튼 자리에 칩으로 보인다.
     첫 단추의 아이콘이 입력 글자와 같은 세로줄에 오게 단추 안 여백(9px)만큼 왼쪽으로 당긴다 */
  .options {
    grid-column: 2;
    display: flex;
    align-items: center;
    gap: 2px;
    height: 26px;
    margin-left: -9px;
  }
  .anchor {
    position: relative;
    display: inline-flex;
  }
  .option {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 26px;
    padding: 0 9px;
    border-radius: 9px;
    font-size: 13px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  /* 업무 상세의 값 단추처럼 바탕 없이 글자색만: 올리거나 팝업을 펼치면 보라 */
  .option:hover,
  .option.open {
    color: var(--ac);
  }
  .option.set {
    padding: 0 3px;
  }
  .tilde {
    font-size: 13px;
    color: var(--tx-3);
  }
  .pair {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }
  /*
    앱 안은 한 줄이라 단추 줄이 길어지면 입력 칸이 좁아진다. 시작 · 끝을 둘 다 고른 칸은 보라 칸 하나에 두 줄로 쌓는다.
    줄마다 따로 누르는 단추이고, 팝업은 칸(.pair) 가운데 아래에 뜬다.
  */
  .stack {
    flex-direction: column;
    align-items: stretch;
    gap: 0;
    padding: 2px 0;
    border-radius: 10px;
  }
  .stack .anchor {
    position: static;
  }
  .stack .tilde {
    display: none;
  }
  /* 앱 안 단추 높이(.inline .option 30px)보다 앞서도록 .inline 을 붙인다 */
  .inline .stack .option {
    height: 15px;
    padding: 0 9px;
  }
  .stack .option :global(.chip) {
    height: auto;
    padding: 0;
    background: none;
    color: inherit;
    font-size: 12px;
    line-height: 15px;
  }
  /* 글자색은 칸의 칩 색(.hue-soft)을 따르고, 올리거나 팝업을 펼치면 보라 */
  .stack .option:not(:hover, .open) {
    color: inherit;
  }
  /* 칸이 좁은데 날짜를 골라 단추 줄이 붐비면 글자 · 요일을 빼고 아이콘 · 날짜만 둔다 (설명은 버튼에 마우스를 올리면 뜬다) */
  @container quickadd (max-width: 440px) {
    .crowded .word,
    .crowded .weekday {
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
  /* 한 줄이라 모서리는 높이의 절반(양 끝이 반원) */
  .inline .box {
    grid-template-columns: auto minmax(0, 1fr) auto;
    height: 48px;
    padding: 0 7px 0 8px;
    border-radius: 24px;
    background: var(--fill);
  }
  .inline .options {
    grid-column: 3;
    grid-row: 1;
    height: auto;
    margin-left: 0;
  }
  .inline .option {
    height: 30px;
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
    grid-row: 1;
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

  /*
    빠른 입력 창의 입력 카드: 창은 투명하고 이 카드가 흰 바탕 · 그라데이션 테두리 · 그림자를 그린다.
    팝업처럼 불투명하게 두어 뒤 화면의 글자가 비치지 않고, 그림자로 카드와 팝업이 둘 다 떠 있어 보이게 한다.
    그림자가 들어갈 자리는 QuickWindow 의 .card 여백이 남긴다 (위 12 · 양옆 18 · 아래 24px).
  */
  .window .sheet {
    position: relative;
    padding: 4px 10px;
    border-radius: 18px;
    background: var(--surface);
    box-shadow: 0 6px 18px rgb(16 24 40 / 0.16);
  }
  /* 그라데이션 테두리: 안쪽을 비워 테두리만 남긴다 */
  .window .sheet::before {
    content: "";
    position: absolute;
    inset: 0;
    padding: 2px;
    border-radius: inherit;
    background: var(--ring);
    mask:
      linear-gradient(#000 0 0) content-box,
      linear-gradient(#000 0 0);
    mask-composite: exclude;
    pointer-events: none;
  }
  .window .box {
    padding: 4px;
  }
  .window .plus {
    background: var(--ring);
    color: #fff;
  }
  .window input {
    font-size: 16px;
  }
  /* 입력 카드 아래 투명한 자리에 뜬 팝업. 가로 자리는 dockUnder 가 정한다. 아래 여백은 QuickWindow 의 .card 아래 여백(24px)과 합쳐 팝업 그림자가 잘리지 않을 만큼 둔다 */
  .drawer {
    display: flex;
    padding: 4px 0 12px;
  }
  /* 입력 카드와 팝업 사이는 위 여백 4px 하나로 맞춘다 (달력 · 시간 목록의 inline 모양이 가진 위 여백은 뺀다) */
  .drawer > :global(*) {
    margin-top: 0;
  }
  /* 작은 창이라 달력을 앱 안 팝업(300px)보다 작게 둔다. 날짜 동그라미는 칸 너비를 따라 줄어든다 */
  .drawer :global(.picker) {
    width: 236px;
  }
  /* 우선순위 팝업도 작게 줄인 달력에 맞춰 줄인다 (칩 높이 30 -> 26px, 글자 13.5 -> 12.5px) */
  .drawer :global(.menu) {
    gap: 4px;
    padding: 5px;
  }
  .drawer :global(.menu button .chip) {
    height: 26px;
    padding: 0 10px;
    font-size: 12.5px;
  }
  .window .preview {
    display: flex;
    height: 46px;
    padding: 0 12px;
    border-top: 1px solid rgb(0 0 0 / 0.07);
    color: var(--tx-2);
  }
</style>
