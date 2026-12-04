<!--
  할 일 추가 입력 칸. 달력 머리 줄과 빠른 입력 창이 함께 쓴다.
  한 줄에 적은 글을 풀어(날짜 · 우선순위 · 칩) 읽은 말에 옅은 바탕을 깔고, 값은 값 줄 한 곳에만 보여 준다. Enter 로 저장한다.
  값 줄의 단추로 날짜 · 시간 · 우선순위를 고를 수도 있다. 단추로 고르면 글에 적은 같은 종류의 말은 지운다 (값이 두 곳에 다르게 보이지 않게).
  날짜와 시간은 일정 칩 하나에 모은다. 칩 안의 날짜 · 시각을 따로 눌러 고친다. 기간은 「시작일 시각 ~ 마감일 시각」 순서로 적는다 (업무 상세와 같다).
  하루인지 기간인지는 달력 아래의 「하루 | 기간」 전환으로 고른다.
  시간은 글에서 읽지 않고 단추로만 고른다 (「3시 방향 점검」 같은 제목을 시각으로 잘못 읽지 않게).
  종료 시각은 시작 시각이 있어야 고를 수 있다. 하루짜리면 그날 끝나는 시각, 기간이면 마감일의 시각이다 (업무 상세와 같은 규칙).
  팝업(달력 · 시간 목록 · 우선순위)은 달력 머리 줄에서는 단추 아래에 떠 있고, 빠른 입력 창에서는 입력 카드(.sheet) 아래의 투명한 자리에 따로 뜬다
  (창 밖으로는 띄울 수 없어서 흐름 안에 두고, QuickWindow 가 늘어난 높이에 창을 맞춘다).
-->
<script lang="ts">
  import { Priority, type Task } from "$lib/api";
  import { md, mdw, weekdayName, type ISODate } from "$lib/core/dates";
  import { parseQuick, stripQuick } from "$lib/core/parseQuick";
  import { shiftedEndTime, type DateRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
  import ChipPill from "$lib/ui/ChipPill.svelte";
  import DatePicker from "$lib/ui/DatePicker.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import type { IconName } from "$lib/ui/icons";
  import PriorityChip from "$lib/ui/PriorityChip.svelte";
  import SpreadMenu from "$lib/ui/SpreadMenu.svelte";
  import TimePicker from "$lib/ui/TimePicker.svelte";
  import { PRIORITY_OPTIONS } from "$lib/ui/priority";

  interface Props {
    /** inline: 달력 머리 줄에 놓이는 한 줄 모양, window: 빠른 입력 창 안의 두 줄 모양 */
    variant?: "inline" | "window";
    /** 저장을 마친 뒤 불린다 */
    onadded?: (task: Task) => void;
  }
  let { variant = "inline", onadded }: Props = $props();

  const PARSED_PRIORITY = { 1: Priority.PriorityHigh, 2: Priority.PriorityNormal, 3: Priority.PriorityLow } as const;
  const NO_DATES: DateRange = { start: "", due: "" };

  /** 팝업. date 는 시작일 달력(하루 · 기간 전환이 있다), due 는 기간의 마감일 달력 */
  type Popover = "date" | "due" | "time" | "priority";
  /**
   * 시작일 달력에서 다음에 누르는 날짜의 뜻.
   * day: 그날 하루, from: 새 기간의 시작일, to: 새 기간의 마감일, edit: 이미 있는 기간의 시작일
   */
  type DateStep = "day" | "from" | "to" | "edit";
  const STEP_HINT: Record<DateStep, string> = { day: "", from: "시작일 선택", to: "마감일 선택", edit: "시작일 선택" };

  let text = $state("");
  let saving = $state(false);
  // 단추로 고른 값. 글에 적은 값이 있으면 그쪽이 먼저다.
  let picked = $state<DateRange>(NO_DATES);
  // 고르지 않았으면 null 이고 저장할 때 보통이 된다. 「보통」도 직접 고르면 칩으로 보여야 해서 둘을 나눈다.
  let pickedPriority = $state<Priority | null>(null);
  let pickedTime = $state("");
  let pickedDueTime = $state("");
  let popover = $state<Popover | null>(null);
  let step = $state<DateStep>("day");
  /** 팝업을 연 단추. 빠른 입력 창에서는 팝업을 이 단추 아래에 둔다 */
  let opener = $state.raw<HTMLElement | null>(null);
  let root: HTMLDivElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();
  let mirror: HTMLSpanElement | undefined = $state();

  const parsed = $derived(parseQuick(text, clock.today, prefs.weekFirst));
  // 저장될 값: 글에 적은 것 → 단추로 고른 것 순으로 고른다.
  const start = $derived(parsed.start || picked.start);
  const due = $derived(parsed.start ? parsed.due : picked.due || start);
  const oneDay = $derived(start === due);
  // 날짜가 없으면 시각도 없다.
  const time = $derived(start ? pickedTime : "");
  // 종료 시각은 시작 시각이 있어야 하고, 하루짜리인데 시작보다 이르면(기간을 하루로 줄인 경우) 뺀다. 서버도 같은 규칙으로 지운다.
  const dueTime = $derived(!time || (oneDay && pickedDueTime < time) ? "" : pickedDueTime);
  const typedPriority = $derived(parsed.tokens.some((t) => t.kind === "prio"));
  /** 보여 줄 우선순위. 적지도 고르지도 않았으면 null */
  const priority = $derived(typedPriority ? PARSED_PRIORITY[parsed.prio] : pickedPriority);

  /** 팝업을 카드 아래에 펼치는지 (빠른 입력 창) */
  const docked = $derived(variant === "window");
  /** 달력 머리 줄은 한 줄이라, 일정 칩에 값이 둘 이상(기간이거나 시각이 있음)이면 두 줄로 쌓아 입력 칸이 좁아지지 않게 한다 */
  const stacked = $derived(!docked && start !== "" && (!oneDay || time !== ""));

  /** 입력한 글을 읽은 말(kind 있음)과 나머지로 나눈 조각. 입력 칸 뒤에 겹쳐서 읽은 말에만 옅은 바탕을 깐다 */
  const pieces = $derived.by(() => {
    const out: { text: string; kind?: string }[] = [];
    let at = 0;
    for (const t of parsed.tokens) {
      out.push({ text: text.slice(at, t.from) }, { text: text.slice(t.from, t.to), kind: t.kind === "prio" ? `prio${parsed.prio}` : t.kind });
      at = t.to;
    }
    out.push({ text: text.slice(at) });
    return out;
  });

  // 글이 칸보다 길어 옆으로 밀리면 뒤에 깐 바탕도 같이 민다. 글이 바뀔 때와 커서를 옮길 때(onscroll) 맞춘다.
  $effect(() => {
    void text;
    syncMirror();
  });
  function syncMirror() {
    if (mirror && input) mirror.scrollLeft = input.scrollLeft;
  }

  export function focus() {
    input?.focus();
  }

  /** 지난 글과 단추로 고른 값을 지운다 (빠른 입력 창이 다시 나타날 때). */
  export function reset() {
    text = "";
    clearPicks();
  }

  function clearPicks() {
    picked = NO_DATES;
    pickedPriority = null;
    pickedTime = "";
    pickedDueTime = "";
    popover = null;
  }

  /** 팝업을 연다. 열려 있는 팝업의 단추를 다시 누르면 닫힌다. */
  function toggle(which: Popover, e: MouseEvent & { currentTarget: HTMLElement }) {
    if (popover === which) {
      popover = null;
      return;
    }
    popover = which;
    opener = e.currentTarget;
    if (which === "date") step = oneDay ? "day" : "edit";
  }

  /** 빠른 입력 창에서 팝업이 창 양 끝에 붙지 않게 두는 여백(px). 그림자가 창 끝에서 잘리지 않을 만큼 */
  const DOCK_INSET = 8;

  /**
   * 빠른 입력 창: 입력 카드 아래에 펼친 팝업을 연 단추 아래 가운데에 둔다 (달력 머리 줄의 떠 있는 팝업과 같은 자리).
   * 창 밖으로 나가지 않게 양 끝에서 멈춘다. 값을 골라 단추가 다른 모양으로 바뀌어도 팝업은 처음 자리에 둔다.
   */
  function dockUnder(node: HTMLElement, opener: HTMLElement | null) {
    const place = (button: HTMLElement | null) => {
      const popup = node.firstElementChild;
      if (!root || !button?.isConnected || !(popup instanceof HTMLElement)) return;
      const box = root.getBoundingClientRect();
      const at = button.getBoundingClientRect();
      const left = at.left + at.width / 2 - box.left - popup.offsetWidth / 2;
      node.style.paddingLeft = `${Math.max(DOCK_INSET, Math.min(left, box.width - popup.offsetWidth - DOCK_INSET))}px`;
    };
    place(opener);
    return { update: place };
  }

  /** 팝업을 닫고, 글을 이어 쓸 수 있게 커서를 입력 칸에 돌려준다. */
  function closePopover() {
    popover = null;
    input?.focus();
  }

  /** 단추로 날짜를 정한다. 글에 적은 날짜는 지우고, 날짜를 지우면 시각도 함께 지운다. */
  function setDates(start: ISODate | "", due: ISODate | "") {
    text = stripQuick(text, "date", clock.today, prefs.weekFirst);
    picked = { start, due };
    if (!start) pickedTime = pickedDueTime = "";
  }

  /** 시작일 달력에서 날짜를 눌렀을 때. 「지우기」(빈 글자)는 날짜 미정으로 돌린다. */
  function pickDate(date: ISODate | "") {
    // 새 기간: 시작일을 누르면 닫지 않고 마감일을 기다린다. 마감일 차례에 시작일보다 이른 날을 누르면 그날부터 다시 고른다.
    if (date !== "" && (step === "from" || (step === "to" && date < start))) {
      setDates(date, date);
      step = "to";
      return;
    }
    if (date === "" || step === "day") setDates(date, date);
    else if (step === "to") setDates(start, date);
    // 있는 기간의 시작일만 옮긴다. 마감일을 넘기면 그날 하루짜리가 된다.
    else setDates(date, date > due ? date : due);
    closePopover();
  }

  /** 달력의 「하루 | 기간」 전환. 하루로 바꾸면 시작일만 남기고, 기간으로 바꾸면 고른 날을 시작일로 두고 마감일을 기다린다. */
  function setRanging(range: boolean) {
    if (!range && start) setDates(start, start);
    step = !range ? "day" : start ? "to" : "from";
  }

  /** 마감일 달력에서 날짜를 눌렀을 때. 「하루로」(빈 글자)는 마감일을 시작일로 돌린다. */
  function pickDue(date: ISODate | "") {
    setDates(start, date || start);
    closePopover();
  }

  /**
   * 시작 시각을 정한다. 하루짜리면 종료 시각도 같은 길이만큼 함께 옮기고, 지우면(빈 글자) 종료 시각도 지운다.
   * 팝업을 닫은 뒤에 오는 값은 버린다: 시간 칸에 적다가 Esc 로 닫으면 커서가 옮겨지면서 적던 값이 뒤늦게 온다.
   */
  function pickTime(next: string) {
    if (popover !== "time") return;
    pickedDueTime = !next ? "" : oneDay ? shiftedEndTime(time, dueTime, next) : pickedDueTime;
    pickedTime = next;
  }

  function pickDueTime(next: string) {
    if (popover === "time") pickedDueTime = next;
  }

  /** 우선순위를 고른다. 고른 것을 다시 누르면 고르지 않은 상태로 돌아간다. 글에 적은 우선순위는 지운다. */
  function pickPriority(value: Priority) {
    const next = priority === value ? null : value;
    text = stripQuick(text, "prio", clock.today, prefs.weekFirst);
    pickedPriority = next;
    closePopover();
  }

  async function submit() {
    if (!parsed.title || saving) return;
    saving = true;
    const task = await actions.add({ title: parsed.title, start, due, time, dueTime, priority: priority ?? Priority.PriorityNormal, chipNames: parsed.chips });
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

  /** 팝업과 그 단추 바깥을 누르면 팝업을 닫는다. */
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
    <SpreadMenu inline={docked} items={PRIORITY_OPTIONS} isSelected={(o) => o.value === priority} onpick={(o) => pickPriority(o.value)}>
      {#snippet children(o)}<PriorityChip value={o.value} />{/snippet}
    </SpreadMenu>
  {:else if which === "time"}
    <!-- 하루짜리면 종료 시각은 시작 시각보다 늦어야 한다 -->
    <TimePicker
      inline={docked}
      value={time}
      onpick={pickTime}
      end={{ value: dueTime, min: oneDay ? time : "", onpick: pickDueTime }}
      onclose={closePopover}
    />
  {:else}
    <!-- 시작일 달력과 마감일 달력을 바꿔 열면 새로 만들어서, 그 날짜가 든 달부터 보여 준다 -->
    {#key which}
      <DatePicker
        inline={docked}
        label={which === "due" ? "마감일 고르기" : "날짜 고르기"}
        value={which === "due" ? due : start}
        range={start ? { start, due } : undefined}
        min={which === "due" ? start : ""}
        today={clock.today}
        weekFirst={prefs.weekFirst}
        holidayName={(date) => data.holidayName(date)}
        span={which === "date" ? { range: step !== "day", onchange: setRanging } : undefined}
        hint={which === "due" ? "마감일 선택" : STEP_HINT[step]}
        clearLabel={which === "due" ? "하루로" : undefined}
        onpick={which === "due" ? pickDue : pickDate}
      />
    {/key}
  {/if}
{/snippet}

<!-- 일정 칩의 조각 하나. 조각마다 따로 눌려 그 값의 팝업을 연다. weekday 는 칸이 좁으면 빠지는 요일, add 는 아직 없는 값을 넣는 조각 -->
{#snippet zone(which: Popover, title: string, label: string, look: { icon?: IconName; weekday?: string; add?: boolean } = {})}
  <button type="button" class="zone" class:add={look.add} class:open={popover === which} {title} aria-label={look.add ? title : undefined} aria-expanded={popover === which} onclick={(e) => toggle(which, e)}>
    {#if look.icon}<Icon name={look.icon} size={14} />{/if}<span class:word={look.add}>{label}{#if look.weekday}<span class="weekday">{` (${look.weekday})`}</span>{/if}</span>
  </button>
{/snippet}

<div class="quickadd {variant}" bind:this={root}>
  <!-- 입력 카드: 빠른 입력 창에서는 입력 줄과 값 줄을 둥근 흰 카드로 감싼다 (팝업은 카드 밖) -->
  <div class="sheet">
    <div class="box">
      <!-- label 로 감싸서 + 를 눌러도 입력 칸에 커서가 간다 -->
      <label class="entry">
        <span class="plus"><Icon name="plus" size={16} /></span>
        <span class="field">
          <span class="mirror" bind:this={mirror} aria-hidden="true">{#each pieces as piece, i (i)}{#if piece.kind}<mark class={piece.kind}>{piece.text}</mark>{:else}{piece.text}{/if}{/each}</span>
          <input
            bind:this={input}
            bind:value={text}
            {onkeydown}
            onscroll={syncMirror}
            placeholder={docked ? "할 일 입력 · 예) 내일 주간 회의 #팀 !높음" : "할 일 추가"}
            autocomplete="off"
            spellcheck="false"
          />
        </span>
      </label>

      <!-- data-keep-selection: 팝업의 빈 곳을 누른 것을 "달력 바깥을 눌러 날짜 선택 풀기"로 치지 않는다 (MainWindow) -->
      <div class="values" data-keep-selection>
        <!-- 날짜가 정해지면 「날짜」 단추가 일정 칩으로 바뀐다. 떠 있는 팝업은 둘이 바뀌어도 그대로 있도록 같은 자리에 둔다 -->
        <span class="anchor" data-popover-anchor>
          {#if !start}
            <button type="button" class="ghost" class:open={popover === "date"} title="날짜 고르기" aria-label="날짜 고르기" aria-expanded={popover === "date"} onclick={(e) => toggle("date", e)}>
              <Icon name="calendar" size={16} /><span class="word">날짜</span>
            </button>
          {:else}
            <span class="sched hue-soft" class:stacked style:--h={285}>
              {#if stacked}
                <!-- 두 줄: 하루짜리는 위 날짜 · 아래 시간, 기간은 위 시작 · 아래 마감. 요일은 시각이 없을 때만 적는다 -->
                <span class="lines">
                  <span class="line">
                    {@render zone("date", "날짜 고르기", md(start), { weekday: oneDay || !time ? weekdayName(start) : "" })}
                    {#if !oneDay && time}{@render zone("time", "시간 고르기", time)}{/if}
                  </span>
                  <span class="line">
                    {#if oneDay}
                      {@render zone("time", "시간 고르기", dueTime ? `${time} ~ ${dueTime}` : time)}
                    {:else}
                      {@render zone("due", "마감일 고르기", md(due), { weekday: time ? "" : weekdayName(due) })}
                      {#if dueTime}{@render zone("time", "시간 고르기", dueTime)}{/if}
                    {/if}
                  </span>
                </span>
                {#if !time}{@render zone("time", "시간 고르기", "시간", { icon: "clock", add: true })}{/if}
              {:else}
                {@render zone("date", "날짜 고르기", md(start), { icon: "calendar", weekday: weekdayName(start) })}
                {#if !oneDay}
                  {#if time}{@render zone("time", "시간 고르기", time)}{/if}
                  <span class="tilde">~</span>
                  {@render zone("due", "마감일 고르기", md(due), { weekday: weekdayName(due) })}
                  {#if dueTime}{@render zone("time", "시간 고르기", dueTime)}{/if}
                {:else if time}
                  {@render zone("time", "시간 고르기", dueTime ? `${time} ~ ${dueTime}` : time)}
                {/if}
                {#if !time}{@render zone("time", "시간 고르기", "시간", { icon: "clock", add: true })}{/if}
              {/if}
            </span>
          {/if}
          {#if !docked && popover && popover !== "priority"}{@render popup(popover)}{/if}
        </span>

        <span class="anchor" data-popover-anchor>
          <button
            type="button"
            class="ghost"
            class:set={priority !== null}
            class:open={popover === "priority"}
            title="우선순위 고르기"
            aria-label="우선순위 고르기"
            aria-expanded={popover === "priority"}
            onclick={(e) => toggle("priority", e)}
          >
            {#if priority === null}
              <Icon name="priority" size={16} /><span class="word">우선순위</span>
            {:else}
              <PriorityChip value={priority} />
            {/if}
          </button>
          {#if popover === "priority" && !docked}{@render popup("priority")}{/if}
        </span>

        {#if parsed.chips.length > 0}
          <!-- 칸이 넉넉하면 칩 이름을, 좁으면 개수만 보여 준다 -->
          <span class="tags">
            {#each parsed.chips as name (name)}
              {@const chip = data.findChip(name)}
              <ChipPill hue={chip?.hue}>{chip?.name ?? `#${name}`}</ChipPill>
            {/each}
          </span>
          <span class="tag-count" title={parsed.chips.map((name) => `#${name}`).join(" ")}>
            <ChipPill><Icon name="hash" size={12} />{parsed.chips.length}</ChipPill>
          </span>
        {/if}

        {#if docked}
          <button type="button" class="submit" class:ready={parsed.title !== ""} title="추가 (Enter)" aria-disabled={parsed.title === ""} onclick={submit}>추가<kbd>↵</kbd></button>
        {/if}
      </div>
    </div>
  </div>

  {#if docked && popover}
    <div class="drawer" data-popover-anchor use:dockUnder={opener}>{@render popup(popover)}</div>
  {/if}
</div>

<style>
  .quickadd {
    position: relative;
    flex: 1;
    min-width: 0;
  }
  /*
    빠른 입력 창은 두 줄: 위는 입력 칸, 아래는 값 줄(일정 칩 · 우선순위 · 칩 · 추가). 값을 다 골라도 입력 칸이 좁아지지 않는다.
    + 동그라미는 왼쪽 칸에서 두 줄의 세로 가운데에 둔다. 입력 칸과 값 줄은 오른쪽 칸에 같은 왼쪽 선으로 쌓는다.
    달력 머리 줄(.inline)은 한 줄: 같은 칸 나누기에 값 줄을 오른쪽 셋째 칸으로 옮긴다.
  */
  .box {
    /* 너비를 재는 기준(container)이 되면 쌓임 맥락도 따로 생긴다. 떠 있는 팝업이 달력 위에 오도록 순서를 준다. */
    position: relative;
    z-index: 7;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    gap: 4px 12px;
    border: 2px solid transparent;
    container: quickadd / inline-size;
  }
  /* label 은 칸 나누기에 끼지 않는다 */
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
  /* 입력 칸과 그 뒤에 겹친 바탕(.mirror)은 글꼴 · 크기가 같아야 글자와 바탕이 어긋나지 않는다. 둘 다 이 칸의 것을 물려받는다 */
  .field {
    grid-column: 2;
    position: relative;
    min-width: 0;
    height: 30px;
    line-height: 30px;
  }
  input {
    position: relative;
    display: block;
    width: 100%;
    height: 100%;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
  }
  input::placeholder {
    color: var(--tx-3);
  }
  /* 읽은 말(날짜 · 우선순위 · 칩)의 옅은 바탕. 글자는 위의 입력 칸이 그리므로 여기 글자는 보이지 않게 둔다 */
  .mirror {
    position: absolute;
    inset: 0;
    overflow: hidden;
    white-space: pre;
    color: transparent;
    pointer-events: none;
  }
  /* 글자 폭을 바꾸지 않게 안쪽 여백 대신 같은 색 테두리 그림자로 바탕을 1px 넓힌다 (더 넓히면 나란히 적은 말의 바탕이 서로 붙는다) */
  mark {
    --mark: oklch(0.93 0.05 var(--h, 285));
    border-radius: 5px;
    background: var(--mark);
    box-shadow: 0 0 0 1px var(--mark);
    color: transparent;
  }
  .prio1 {
    --h: 22;
  }
  .prio2 {
    --mark: var(--yellow-soft);
  }
  .prio3 {
    --h: 230;
  }
  mark.chip {
    --mark: var(--fill-strong);
  }

  /*
    값 줄. 첫 단추의 아이콘이 입력 글자와 같은 세로줄에 오게 단추 안 여백(8px)만큼 왼쪽으로 당긴다.
    바탕이 있는 일정 칩은 당긴 만큼 다시 민다 (칩의 왼쪽 끝이 입력 글자와 맞는다).
  */
  .values {
    grid-column: 2;
    display: flex;
    align-items: center;
    gap: 4px;
    min-width: 0;
    height: 28px;
    margin-left: -8px;
  }
  .anchor {
    position: relative;
    display: inline-flex;
  }
  /* 아직 값이 없는 단추: 바탕 없이 글자색만. 올리거나 팝업을 펼치면 보라 */
  .ghost {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 26px;
    padding: 0 8px;
    border-radius: 9px;
    font-size: 13px;
    color: var(--tx-2);
    white-space: nowrap;
  }
  .ghost:hover,
  .ghost.open {
    color: var(--ac);
  }
  .ghost.set {
    padding: 0 4px;
  }
  .ghost:focus-visible,
  .zone:focus-visible,
  .submit:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }

  /* 일정 칩: 날짜와 시각을 한 칩에 모으고, 조각마다 따로 누른다 */
  .sched {
    display: inline-flex;
    height: 26px;
    margin-left: 8px;
    border-radius: 13px;
    font-size: 12.5px;
    font-weight: 500;
    white-space: nowrap;
    animation: pop 0.22s cubic-bezier(0.16, 1, 0.3, 1) both;
  }
  @keyframes pop {
    from {
      opacity: 0;
      scale: 0.82;
    }
  }
  .zone {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 0 5px;
    border-radius: 13px;
  }
  .sched > .zone:first-child {
    padding-left: 9px;
  }
  .sched > .zone:last-child {
    padding-right: 10px;
  }
  /* 칩 안에서 어느 조각이 눌리는지 보이게, 올린 조각만 밝게 한다 */
  .zone:hover,
  .zone.open {
    background: var(--glass);
    color: var(--ac);
  }
  .add {
    font-weight: 400;
    opacity: 0.75;
  }
  .add:hover,
  .add.open {
    opacity: 1;
  }
  .tilde {
    align-self: center;
    padding: 0 1px;
    opacity: 0.55;
  }
  /* 두 줄로 쌓은 일정 칩 (달력 머리 줄에서 기간이나 시각을 고른 경우). 줄마다 조각이 가운데로 모인다 */
  .stacked {
    height: 36px;
    padding: 0 5px;
    border-radius: 11px;
    font-size: 12px;
  }
  .lines {
    display: flex;
    flex-direction: column;
    justify-content: center;
  }
  .line {
    display: flex;
    justify-content: center;
    height: 16px;
  }
  .line .zone {
    padding: 0 4px;
    border-radius: 6px;
  }
  /* 쌓은 칩 옆의 「시간」 넣기는 아이콘만 둔다 */
  .sched.stacked > .zone {
    align-self: center;
    height: 26px;
    padding: 0 4px;
    border-radius: 8px;
  }
  .sched.stacked > .zone .word {
    display: none;
  }

  /* 글에 적은 칩. 자리가 모자라면 뒤쪽 칩부터 가려진다 (빠른 입력 창에서는 값 줄 너비 안에서 줄어들어 추가 단추가 밀려나지 않는다) */
  .tags {
    display: flex;
    gap: 4px;
    min-width: 0;
    overflow: hidden;
  }
  .tag-count {
    display: none;
  }
  .tag-count :global(.chip) {
    gap: 3px;
    padding: 0 8px;
  }
  /* 칸이 좁으면 글자 · 요일을 빼고 아이콘 · 날짜만 둔다 (설명은 단추에 마우스를 올리면 뜬다). 칩은 개수만 보여 준다 */
  @container quickadd (max-width: 440px) {
    .word,
    .weekday,
    .tags {
      display: none;
    }
    .tag-count {
      display: inline-flex;
    }
  }

  /* 마우스로도 추가할 수 있게 값 줄 오른쪽 끝에 둔다. 제목이 있으면 보라색이 된다 */
  .submit {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 26px;
    margin-left: auto;
    padding: 0 2px 0 10px;
    border-radius: 9px;
    font-size: 12.5px;
    color: var(--tx-3);
    white-space: nowrap;
  }
  .submit kbd {
    display: grid;
    place-items: center;
    width: 22px;
    height: 20px;
    border-radius: 6px;
    background: var(--fill);
    font: 600 11px var(--font);
  }
  .submit.ready {
    color: var(--ac);
    font-weight: 600;
  }
  .submit.ready kbd {
    background: var(--ac-soft);
  }

  /* 달력 머리 줄: 평소엔 옅은 칸, 커서가 들어오면 그라데이션 테두리 */
  /* 한 줄이라 모서리는 높이의 절반(양 끝이 반원) */
  .inline .box {
    grid-template-columns: auto minmax(0, 1fr) auto;
    height: 48px;
    padding: 0 7px 0 8px;
    border-radius: 24px;
    background: var(--fill);
  }
  .inline .values {
    grid-column: 3;
    grid-row: 1;
    gap: 2px;
    height: auto;
    margin-left: 0;
  }
  .inline .ghost {
    height: 30px;
  }
  .inline .sched {
    margin-left: 0;
  }
  /*
    한 줄이라 값 줄이 넓어지는 만큼 입력 칸이 좁아진다. 칩 이름은 입력 칸에 130px 쯤 남기고 남는 폭만 쓴다
    (440px = + 동그라미 · 여백 75 + 일정 칩 150 + 우선순위 80 + 입력 칸 130 남짓). 그 폭도 안 나오는 너비에서는 개수만 보여 준다.
  */
  .inline .tags {
    max-width: min(100cqw - 440px, 200px);
  }
  @container quickadd (max-width: 520px) {
    .inline .tags {
      display: none;
    }
    .inline .tag-count {
      display: inline-flex;
    }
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
  .inline .field {
    font-size: 15px;
  }

  /*
    빠른 입력 창의 입력 카드: 창은 투명하고 이 카드가 흰 바탕 · 그라데이션 테두리 · 그림자를 그린다.
    팝업처럼 불투명하게 두어 뒤 화면의 글자가 비치지 않고, 그림자로 카드와 팝업이 둘 다 떠 있어 보이게 한다.
    그림자가 들어갈 자리는 QuickWindow 의 .card 여백이 남긴다 (위 12 · 양옆 18 · 아래 24px).
  */
  .window .sheet {
    position: relative;
    padding: 4px 8px;
    border-radius: 20px;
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
  .window .field {
    font-size: 16px;
    font-weight: 500;
  }
  .window input::placeholder {
    font-weight: 400;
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
  /* 작은 창이라 달력을 앱 안 팝업(300px)보다 작게 둔다. 아래 줄의 전환 · 오늘 · 내일 · 지우기가 한 줄에 들어가는 너비다 */
  .drawer :global(.picker) {
    width: 272px;
  }
  .drawer :global(.picker .grid button) {
    width: min(32px, 100%);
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
</style>
