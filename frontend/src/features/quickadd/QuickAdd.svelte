<!--
  할 일 추가 입력 칸. 달력 머리 줄과 빠른 입력 창이 함께 쓴다.
  값(날짜 · 시간 · 우선순위)은 값 줄 한 곳에만 보여 주고, 값 줄의 단추로 고른다. Enter 로 저장한다.
  글에서 읽는 것은 날짜뿐이다 (「내일」 · 「12/8~12/10」). 읽은 말에는 옅은 바탕을 깐다. 달력으로 날짜를 고르면 글에 적은 날짜는 지운다 (값이 두 곳에 다르게 보이지 않게).
  날짜와 시간은 일정 칩 하나에 모은다. 칩 안의 날짜 · 시각을 따로 눌러 고친다. 기간은 「시작일 시각 ~ 마감일 시각」 순서로 적는다 (업무 상세와 같다).
  달력은 하루를 고르는 것이 기본이고, 달력 머리의 「기간」 스위치를 켜면 시작일과 마감일을 고른다.
  기간을 고를 때는 달력의 시작일 · 마감일 칸 가운데 표시된 쪽에 누른 날짜가 들어간다. 마감일은 시작일보다 이른 날을 누를 수 없다.
  시간 · 우선순위 · 칩은 글에서 읽지 않는다 (「3시 방향 점검」 같은 제목을 잘못 읽지 않게). 칩은 추가한 뒤 업무 상세에서 붙인다.
  「일정」 단추를 켜고 넣으면 끝낼 필요가 없는 일정(반차 · 회의 등)이 된다. 기한이 지나도 기한 지남에 뜨지 않는다.
  종료 시각은 시작 시각이 있어야 고를 수 있다. 하루짜리면 그날 끝나는 시각, 기간이면 마감일의 시각이다 (업무 상세와 같은 규칙).
  팝업(달력 · 시간 목록 · 우선순위)은 달력 머리 줄에서는 단추 아래에 떠 있고, 빠른 입력 창에서는 입력 카드(.sheet) 아래의 투명한 자리에 따로 뜬다
  (창 밖으로는 띄울 수 없어서 흐름 안에 두고, QuickWindow 가 늘어난 높이에 창을 맞춘다).
-->
<script lang="ts">
  import { Kind, Priority, type Task } from "$lib/api";
  import { md, mdw, weekdayName, type ISODate } from "$lib/core/dates";
  import { parseQuick, stripDates } from "$lib/core/parseQuick";
  import { shiftedEndTime, type DateRange } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { toast } from "$lib/state/toast.svelte";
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

  const NO_DATES: DateRange = { start: "", due: "" };

  type Popover = "date" | "time" | "priority";
  /** 기간을 고를 때 달력에서 누른 날짜가 들어갈 칸 */
  type DateTarget = "start" | "due";

  let text = $state("");
  let saving = $state(false);
  // 달력으로 고른 날짜. 글에 적은 날짜가 있으면 그쪽이 먼저다.
  let picked = $state<DateRange>(NO_DATES);
  // 고르지 않았으면 null 이고 저장할 때 보통이 된다. 「보통」도 직접 고르면 칩으로 보여야 해서 둘을 나눈다.
  let priority = $state<Priority | null>(null);
  /** 「일정」 단추: 켜면 끝낼 필요가 없는 일정으로 넣는다 */
  let asEvent = $state(false);
  let pickedTime = $state("");
  let pickedDueTime = $state("");
  let popover = $state<Popover | null>(null);
  /** 달력의 「기간」 스위치. 꺼져 있으면 누른 날 하루를 고른다 */
  let ranging = $state(false);
  let target = $state<DateTarget>("start");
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

  /** 팝업을 카드 아래에 펼치는지 (빠른 입력 창) */
  const docked = $derived(variant === "window");
  /** 달력 머리 줄은 한 줄이라, 일정 칩에 값이 둘 이상(기간이거나 시각이 있음)이면 두 줄로 쌓아 입력 칸이 좁아지지 않게 한다 */
  const stacked = $derived(!docked && start !== "" && (!oneDay || time !== ""));

  /** 입력한 글을 날짜로 읽은 말(read)과 나머지로 나눈 조각. 입력 칸 뒤에 겹쳐서 읽은 말에만 옅은 바탕을 깐다 */
  const pieces = $derived.by(() => {
    const out: { text: string; read?: boolean }[] = [];
    let at = 0;
    for (const t of parsed.tokens) {
      out.push({ text: text.slice(at, t.from) }, { text: text.slice(t.from, t.to), read: true });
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
    priority = null;
    asEvent = false;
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
  }

  /** 하루짜리 칩에는 마감일 조각이 없어서 날짜 조각 하나가 달력의 두 칸을 모두 맡는다 */
  const datesOpen = (which: DateTarget) => popover === "date" && (target === which || oneDay);

  /** 달력을 연다. 시작일 쪽을 누르면 시작일을, 마감일 쪽을 누르면 마감일을 고르는 상태로 연다. 열려 있는 쪽을 다시 누르면 닫힌다. */
  function openDates(which: DateTarget, e: MouseEvent & { currentTarget: HTMLElement }) {
    if (datesOpen(which)) {
      popover = null;
      return;
    }
    popover = "date";
    opener = e.currentTarget;
    ranging = !oneDay;
    target = which;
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
    text = stripDates(text, clock.today, prefs.weekFirst);
    picked = { start, due };
    if (!start) pickedTime = pickedDueTime = "";
  }

  /** 달력에서 날짜를 눌렀을 때. 「지우기」(빈 글자)는 날짜 미정으로 돌린다. */
  function pickDate(date: ISODate | "") {
    if (date === "" || !ranging) {
      setDates(date, date);
    } else if (target === "due") {
      // 달력이 시작일보다 이른 날을 막아 주므로 date 는 시작일과 같거나 늦다.
      setDates(start, date);
    } else {
      // 시작일을 옮겨도 마감일이 그 뒤에 남으면 기간이 그대로 선다. 아니면 닫지 않고 이어서 마감일을 받는다.
      const keep = !oneDay && due > date;
      setDates(date, keep ? due : date);
      if (!keep) {
        target = "due";
        return;
      }
    }
    closePopover();
  }

  /** 달력의 「기간」 스위치. 끄면 시작일만 남기고, 켜면 고른 날을 시작일로 두고 마감일을 받는다. */
  function setRanging(range: boolean) {
    ranging = range;
    if (!range && start) setDates(start, start);
    target = range && start ? "due" : "start";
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

  /** 우선순위를 고른다. 고른 것을 다시 누르면 고르지 않은 상태로 돌아간다. */
  function pickPriority(value: Priority) {
    priority = priority === value ? null : value;
    closePopover();
  }

  async function submit() {
    if (!parsed.title || saving) return;
    saving = true;
    const task = await actions.add({
      kind: asEvent ? Kind.KindEvent : Kind.KindTask,
      title: parsed.title,
      start,
      due,
      time,
      dueTime,
      priority: priority ?? Priority.PriorityNormal,
    });
    saving = false;
    if (!task) return;
    const what = asEvent ? "일정 " : "";
    toast.show(task.start ? `${mdw(task.start)}에 ${what}추가` : `날짜 미정에 ${what}추가`);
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
      end={{ value: dueTime, sameDay: oneDay, onpick: pickDueTime }}
      onclose={closePopover}
    />
  {:else}
    {@const pickingDue = ranging && target === "due"}
    <!-- 고르는 쪽의 날짜를 진하게 표시하고, 마감일을 고를 때는 시작일보다 이른 날을 막는다 -->
    <DatePicker
      inline={docked}
      label="날짜 고르기"
      value={pickingDue ? due : start}
      range={start ? { start, due } : undefined}
      min={pickingDue ? start : ""}
      today={clock.today}
      weekFirst={prefs.weekFirst}
      holidayName={(date) => data.holidayName(date)}
      span={{ range: ranging, onchange: setRanging, target, ontarget: (which) => (target = which) }}
      onpick={pickDate}
    />
  {/if}
{/snippet}

<!-- 일정 칩의 조각 하나. 조각마다 따로 눌려 그 값의 팝업을 연다. weekday 는 칸이 좁으면 빠지는 요일, add 는 아직 없는 값을 넣는 조각 -->
{#snippet zone(which: DateTarget | "time", title: string, label: string, look: { icon?: IconName; weekday?: string; add?: boolean } = {})}
  {@const open = which === "time" ? popover === "time" : datesOpen(which)}
  <button type="button" class="zone" class:add={look.add} class:open {title} aria-label={look.add ? title : undefined} aria-expanded={open} onclick={(e) => (which === "time" ? toggle("time", e) : openDates(which, e))}>
    {#if look.icon}<Icon name={look.icon} size={15} />{/if}<span class:word={look.add}>{label}{#if look.weekday}<span class="weekday">{` (${look.weekday})`}</span>{/if}</span>
  </button>
{/snippet}

<div class="quickadd {variant}" bind:this={root}>
  <!-- 입력 카드: 빠른 입력 창에서는 입력 줄과 값 줄을 둥근 흰 카드로 감싼다 (팝업은 카드 밖) -->
  <div class="sheet">
    <div class="box">
      <!-- label 로 감싸서 + 를 눌러도 입력 칸에 커서가 간다 -->
      <label class="entry">
        <span class="plus"><Icon name="plus" size={docked ? 16 : 15} /></span>
        <span class="field">
          <span class="mirror" bind:this={mirror} aria-hidden="true">{#each pieces as piece, i (i)}{#if piece.read}<mark>{piece.text}</mark>{:else}{piece.text}{/if}{/each}</span>
          <input
            bind:this={input}
            bind:value={text}
            {onkeydown}
            onscroll={syncMirror}
            placeholder="할 일 추가"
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
            <button type="button" class="ghost" class:open={popover === "date"} title="날짜 고르기" aria-label="날짜 고르기" aria-expanded={popover === "date"} onclick={(e) => openDates("start", e)}>
              <Icon name="calendar" size={15} /><span class="word">날짜</span>
            </button>
          {:else}
            <span class="sched hue-soft" class:stacked style:--h={285}>
              {#if stacked}
                <!-- 두 줄: 하루짜리는 위 날짜 · 아래 시간, 기간은 위 시작 · 아래 마감. 요일은 시각이 없을 때만 적는다 -->
                <span class="lines">
                  <span class="line">
                    {@render zone("start", "날짜 고르기", md(start), { weekday: oneDay || !time ? weekdayName(start) : "" })}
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
                {@render zone("start", "날짜 고르기", md(start), { icon: "calendar", weekday: weekdayName(start) })}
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
              <Icon name="priority" size={15} /><span class="word">우선순위</span>
            {:else}
              <PriorityChip value={priority} />
            {/if}
          </button>
          {#if popover === "priority" && !docked}{@render popup("priority")}{/if}
        </span>

        <!-- 분류: 업무 · 일정. 일정은 끝낼 필요가 없어 기한 지남에 뜨지 않는다 -->
        <span class="kinds" role="radiogroup" aria-label="분류">
          {#each [{ on: !asEvent, label: "업무" }, { on: asEvent, label: "일정" }] as o (o.label)}
            <button type="button" role="radio" aria-checked={o.on} class:on={o.on} onclick={() => (asEvent = o.label === "일정")}>{o.label}</button>
          {/each}
        </span>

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
    빠른 입력 창은 두 줄: 위는 입력 칸, 아래는 값 줄(일정 칩 · 우선순위 · 추가). 값을 다 골라도 입력 칸이 좁아지지 않는다.
    + 동그라미는 왼쪽 칸에서 두 줄의 세로 가운데에 둔다. 입력 칸과 값 줄은 오른쪽 칸에 같은 왼쪽 선으로 쌓는다.
    달력 머리 줄(.inline)은 한 줄: 같은 칸 나누기에 값 줄을 오른쪽 셋째 칸으로 옮긴다.

    세로 가운데 맞추기: 값 줄의 단추 · 칩은 높이가 홀수(27px)이고 그 안의 아이콘도 홀수(15px)다.
    12.5 · 13px 글자는 숫자가 9줄, 한글이 11줄로 그려져서 짝수 높이에서는 위가 1px 좁아진다 (ChipPill 의 설명 참고).
    그래서 달력 머리 줄의 입력 상자도 안쪽 높이가 홀수(43px)가 되게 47px 로 둔다.
  */
  .box {
    /* 너비를 재는 기준(container)이 되면 쌓임 맥락도 따로 생긴다. 떠 있는 팝업이 달력 위에 오도록 순서를 준다. */
    position: relative;
    z-index: 7;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    gap: 5px 12px;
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
  /* 날짜로 읽은 말의 옅은 바탕. 글자는 위의 입력 칸이 그리므로 여기 글자는 보이지 않게 둔다 */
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
    --mark: oklch(0.93 0.05 285);
    border-radius: 5px;
    background: var(--mark);
    box-shadow: 0 0 0 1px var(--mark);
    color: transparent;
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
    height: 27px;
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
    height: 27px;
    padding: 0 8px;
    border-radius: 9px;
    font-size: 13px;
    line-height: 17px;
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

  /* 분류 두 단추: 옅은 칸 안에서 고른 쪽만 흰 바탕 · 보라 글자 (상세의 분류 단추와 같은 모양) */
  .kinds {
    display: inline-flex;
    gap: 2px;
    height: 27px;
    padding: 2px;
    border-radius: 9px;
    background: var(--fill);
  }
  .kinds button {
    padding: 0 9px;
    border-radius: 7px;
    font-size: 13px;
    line-height: 17px;
    color: var(--tx-3);
    white-space: nowrap;
  }
  .kinds button:hover {
    color: var(--ac);
  }
  .kinds button.on {
    background: var(--surface);
    color: var(--ac);
    font-weight: 600;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.04),
      0 1px 3px rgb(0 0 0 / 0.09);
  }
  .kinds button:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }

  /* 일정 칩: 날짜와 시각을 한 칩에 모으고, 조각마다 따로 누른다 */
  .sched {
    display: inline-flex;
    height: 27px;
    margin-left: 8px;
    border-radius: 14px;
    font-size: 12.5px;
    font-weight: 500;
    line-height: 17px;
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
    border-radius: 14px;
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
  /*
    두 줄로 쌓은 일정 칩 (달력 머리 줄에서 기간이나 시각을 고른 경우). 줄마다 조각이 가운데로 모인다.
    12px 글자는 줄 높이만으로는 0.5px 위에 놓여서 위 여백 1px 로 내린다 (윗줄 숫자의 위와 아랫줄 숫자의 아래가 같은 여백이 된다).
  */
  .stacked {
    height: 37px;
    padding: 0 5px;
    border-radius: 11px;
    font-size: 12px;
  }
  .lines {
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding-top: 1px;
  }
  .line {
    display: flex;
    justify-content: center;
    height: 16px;
    line-height: 16px;
  }
  .line .zone {
    padding: 0 4px;
    border-radius: 6px;
  }
  /* 쌓은 칩 옆의 「시간」 넣기는 아이콘만 둔다 */
  .sched.stacked > .zone {
    align-self: center;
    height: 27px;
    padding: 0 4px;
    border-radius: 8px;
  }
  .sched.stacked > .zone .word {
    display: none;
  }

  /* 칸이 좁으면 글자 · 요일을 빼고 아이콘 · 날짜만 둔다 (설명은 단추에 마우스를 올리면 뜬다) */
  @container quickadd (max-width: 440px) {
    .word,
    .weekday {
      display: none;
    }
  }

  /* 마우스로도 추가할 수 있게 값 줄 오른쪽 끝에 둔다. 제목이 있으면 보라색이 된다 */
  .submit {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 27px;
    margin-left: auto;
    padding: 0 2px 0 10px;
    border-radius: 9px;
    font-size: 12.5px;
    line-height: 17px;
    color: var(--tx-3);
    white-space: nowrap;
  }
  /* ↵ 는 글자 줄보다 위에 그려지는 기호라 위 여백 2px 로 1px 내려야 칸의 가운데에 온다 */
  .submit kbd {
    display: grid;
    place-items: center;
    width: 22px;
    height: 21px;
    padding-top: 2px;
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
    height: 47px;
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
  .inline .ghost,
  .inline .kinds {
    height: 29px;
  }
  .inline .sched {
    margin-left: 0;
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
    width: 27px;
    height: 27px;
    background: var(--ac-soft);
    color: var(--ac);
  }
  .inline .box:focus-within .plus {
    background: var(--ring);
    color: #fff;
  }
  /* 15px 글자는 줄 높이만으로는 0.5px 위에 놓여서 위 여백 1px 로 내린다. 뒤에 겹친 바탕(.mirror)도 같이 내린다 */
  .inline .field {
    height: 31px;
    padding-top: 1px;
    font-size: 15px;
  }
  .inline .mirror {
    top: 1px;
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
  /* 작은 창이라 달력을 앱 안 팝업(300px)보다 작게 둔다. 머리 줄에 월 이름 · 「기간」 스위치 · 화살표가 여유 있게 들어가는 너비다 */
  .drawer :global(.picker) {
    width: 272px;
  }
  .drawer :global(.picker .grid button) {
    width: min(32px, 100%);
  }
  /* 우선순위 팝업도 작게 줄인 달력에 맞춰 줄인다 (칩 높이 29 -> 25px, 글자 13.5 -> 12.5px) */
  .drawer :global(.menu) {
    gap: 4px;
    padding: 5px;
  }
  .drawer :global(.menu button .chip) {
    height: 25px;
    padding: 0 10px;
    font-size: 12.5px;
    line-height: 17px;
  }
</style>
