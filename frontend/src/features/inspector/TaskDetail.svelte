<!--
  업무 한 건의 상세. 칸을 고치면 바로 저장된다 (글 칸은 Enter 를 누르거나 칸을 벗어날 때).
  맨 위의 두 단추로 분류(업무 · 일정)를 고른다. 상태는 업무에만 있어서 일정이면 「상태」 줄을 감춘다.
  중요는 제목 칸 오른쪽 끝의 「중요」 단추로, 누를 때마다 켜고 끈다 (켜면 달력 막대 · 목록 줄의 제목이 굵어진다).
  속성은 값마다 알약 하나로 놓는다 (상태 / 날짜 / 반복 / 태그 묶음). 값이 없는 속성은 점선 알약이고 누르면 정한다.
  태그 묶음은 모든 태그를 늘어놓아 한 번 눌러 붙이고 뗀다. 두 줄을 넘으면 「+N개」로 접는다.
  ▾ 가 붙은 알약은 목록에서 고른다.
  목록 · 시간 목록은 알약이 줄바꿈되어 오른쪽 끝에 있어도 칸 밖으로 잘리지 않게 알약이 아니라 묶음 아래에 띄운다.
  날짜 달력은 칸 너비를 거의 다 써서 날짜 묶음 아래에 펼친다.
-->
<script lang="ts">
  import { onMount, tick, untrack } from "svelte";
  import { Kind, Repeat, Status, type Task, type TaskPatch } from "$lib/api";
  import { chipKey } from "$lib/core/chips";
  import { md, toDate, weekdayName, type ISODate } from "$lib/core/dates";
  import { foldedCount } from "$lib/core/layout";
  import { checkProgress, customRemind, editedRange, isEvent, REMIND_OFF, REMIND_PRESETS, REMIND_UNITS, remindLabel, shiftedEndTime, STATUS_LABEL } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { deleteAsk } from "$lib/state/deleteAsk.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import AddLine from "$lib/ui/AddLine.svelte";
  import DatePicker from "$lib/ui/DatePicker.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import ListMenu from "$lib/ui/ListMenu.svelte";
  import Segmented from "$lib/ui/Segmented.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";
  import TimePicker from "$lib/ui/TimePicker.svelte";
  import { escapeCloses } from "$lib/ui/escape";

  interface Props {
    task: Task;
  }
  let { task }: Props = $props();

  const STATUS_OPTIONS = [Status.StatusTodo, Status.StatusDoing, Status.StatusHold, Status.StatusDone].map((value) => ({
    value,
    label: STATUS_LABEL[value] ?? "",
  }));

  // 일정은 반차 · 회의처럼 끝낼 필요가 없는 것이라 상태가 없고, 기한 지남에 뜨지 않는다.
  const KIND_OPTIONS = [
    { value: Kind.KindTask, label: "업무", icon: "task" },
    { value: Kind.KindEvent, label: "일정", icon: "event" },
  ] as const;

  // 반복이 켜진 건을 끝내거나 그 기한이 지나면 다음 건이 생기고, 반복 표시는 그 건으로 넘어간다 (internal/domain/repeat.go).
  const REPEAT_OPTIONS = [
    { value: Repeat.RepeatNone, label: "안 함" },
    { value: Repeat.RepeatDaily, label: "매일" },
    { value: Repeat.RepeatWeekly, label: "매주" },
    { value: Repeat.RepeatMonthly, label: "매월" },
    { value: Repeat.RepeatYearly, label: "매년" },
  ];

  let titleInput: HTMLInputElement | undefined = $state();
  let newChip = $state("");
  /** 펼친 목록 · 달력. 한 번에 하나만 연다 */
  type Open = "status" | "repeat" | "start" | "due" | "startTime" | "dueTime" | "remind";

  let open = $state<Open | null>(null);
  /** 알림 직접 설정 칸: 숫자와 단위(분) */
  let remindAmount = $state<number | null>(null);
  let remindUnit = $state(1);
  const customMinutes = $derived(customRemind(remindAmount, remindUnit));

  const multiDay = $derived(task.start !== "" && task.start !== task.due);
  // 반복 날짜의 예외 건이면 반복 주기는 원본의 것이다. 바꾸면 Go 가 원본에 적용한다.
  const repeat = $derived(data.series.find((s) => s.id === task.seriesId)?.repeat ?? task.repeat);
  const progress = $derived(checkProgress(task));
  // 메모는 최근 것이 위로 온다. 상태 변경처럼 프로그램이 남긴 기록은 여기에 보여 주지 않는다.
  const notes = $derived(task.logs.filter((log) => !log.auto).reverse());
  const monthDay = (s: ISODate) => {
    const d = toDate(s);
    return `${d.getMonth() + 1}월 ${d.getDate()}일`;
  };
  const dayLabel = (s: ISODate) => `${monthDay(s)} (${weekdayName(s)})`;
  const repeatLabel = (repeat: Repeat) => REPEAT_OPTIONS.find((o) => o.value === repeat)?.label ?? "";
  /** 뒤로 가면 돌아갈 곳 */
  const backLabel = $derived(ui.day ? monthDay(ui.day) : "날짜 미정");

  onMount(() => {
    // 방금 만든 업무면 임시 제목을 바로 고쳐 쓸 수 있게 전체를 선택해 둔다.
    if (!ui.renaming) return;
    ui.renaming = false;
    titleInput?.focus();
    titleInput?.select();
  });

  /** 칸의 값을 저장한다. 거절되면(빈 제목 등) 칸을 원래 값으로 되돌린다. */
  async function save(input: HTMLInputElement, patch: TaskPatch, original: string) {
    if (!(await actions.update(task.id, patch))) input.value = original;
  }

  /** 같은 값을 다시 누르면 접는다. */
  function toggle(which: Open) {
    open = open === which ? null : which;
  }

  /** 목록에서 고른 값을 저장하고 목록을 닫는다. 이미 그 값이면 닫기만 한다. */
  function pick(patch: TaskPatch, changed: boolean) {
    open = null;
    if (changed) actions.update(task.id, patch);
  }

  /** 달력에서 날짜를 골랐을 때. 시작일의 「지우기」(빈 글자)는 날짜 미정으로 만든다. */
  function pickDate(field: "start" | "due", value: ISODate | "") {
    open = null;
    const next = editedRange(task, field, value);
    if (next.start !== task.start || next.due !== task.due) actions.setRange(task.id, next);
  }

  /**
   * 시간 목록에서 골랐을 때. 「지우기」(빈 글자)는 시각을 지운다.
   * 하루짜리의 시작 시각을 바꾸면 종료 시각도 같은 길이만큼 함께 옮긴다 (종료가 시작보다 이르지 않게).
   * 목록을 닫는 것은 시간 목록이 따로 알린다 (onclose): 칸에 적고 다른 곳을 누르면 저장만 하고, 그 누름이 제 일을 하게 둔다.
   * 목록을 닫은 뒤에 오는 값은 버린다 (칸에 적다가 Esc 로 닫은 경우).
   */
  function pickTime(which: "startTime" | "dueTime", value: string) {
    if (open !== which) return;
    if (which === "startTime" && value !== task.time) {
      actions.update(task.id, { time: value, dueTime: multiDay ? task.dueTime : shiftedEndTime(task.time, task.dueTime, value) });
    }
    if (which === "dueTime" && value !== task.dueTime) actions.update(task.id, { dueTime: value });
  }

  /** 알림 직접 설정을 저장한다. */
  function setCustomRemind() {
    if (customMinutes === null) return;
    pick({ remind: customMinutes }, customMinutes !== task.remind);
    remindAmount = null;
  }

  // 목록 · 달력 · 새 태그 칸이 펼쳐져 있을 때의 Esc 는 그것만 접는다 (상세는 닫지 않는다)
  const onWindowKeydown = escapeCloses(
    () => open !== null || adding,
    () => {
      open = null;
      if (adding) stopAdding();
    },
  );

  /** 펼친 목록 · 달력은 그것과 여는 단추(data-popover-anchor) 바깥을 누르면 닫는다. */
  function onWindowClick(e: MouseEvent) {
    if (open === null) return;
    if (!e.composedPath().some((n) => n instanceof Element && n.hasAttribute("data-popover-anchor"))) open = null;
  }

  /** 글 칸에서 Enter 를 누르면 칸을 벗어나 저장되게 한다. */
  function blurOnEnter(e: KeyboardEvent & { currentTarget: HTMLInputElement }) {
    if (e.key === "Enter" && !e.isComposing) e.currentTarget.blur();
  }

  /** 단계를 끝냄 · 안 끝냄으로 바꾼다. 저장이 안 되면 체크 칸을 원래대로 돌린다. */
  async function toggleCheck(input: HTMLInputElement, check: { id: number; done: boolean }) {
    if (!(await actions.setCheckDone(check.id, input.checked))) input.checked = check.done;
  }

  /** 태그 줄을 접었을 때 보여 주는 줄 수 */
  const TAG_ROWS = 2;
  /** .pills 의 알약 사이 간격 */
  const PILL_GAP = 8;
  let tagRow: HTMLDivElement | undefined = $state();
  let moreButton: HTMLButtonElement | undefined = $state();
  let tagTail: HTMLElement | undefined = $state();
  const tagButtons: HTMLButtonElement[] = [];
  /** 접었을 때 앞에서 몇 개를 보여 주는지 (알약 너비를 재서 정한다) */
  let shown = $state(Infinity);
  let expanded = $state(false);
  /** 「+ 새 태그」 자리가 입력 칸으로 바뀌어 있는지 */
  let adding = $state(false);

  /**
   * 앞에 둘 태그(이름 기준). 맨 앞은 여기서 새로 만든 태그(최근 것부터, 접혀 있어도 보이게), 그다음은 상세를 열 때 붙어 있던 태그다.
   * 누르는 동안에는 순서를 바꾸지 않아 알약이 손 밑에서 움직이지 않는다. 접을 때 지금 붙은 태그로 다시 정한다.
   */
  const attachedKeys = () => new Set(data.chips.filter((chip) => task.chipIds.includes(chip.id)).map((chip) => chipKey(chip.name)));
  let pinned = $state(untrack(attachedKeys));
  let fresh = $state<string[]>([]);
  const rank = (name: string) => {
    const key = chipKey(name);
    const i = fresh.indexOf(key);
    return i >= 0 ? fresh.length - i + 1 : Number(pinned.has(key));
  };
  const tags = $derived([...data.chips].sort((a, b) => rank(b.name) - rank(a.name)));
  const folded = $derived(!expanded && shown < tags.length);

  /** 알약 너비로 접을 자리를 다시 잰다. 「+N개」 너비가 N 에 따라 달라져서 값이 멈출 때까지 몇 번 잰다. */
  async function fitTags() {
    for (let i = 0; i < 4 && tagRow && tagTail && !expanded; i++) {
      // 줄바꿈은 소수 너비로 정해지므로 반올림한 offsetWidth 가 아니라 실제 너비로 잰다
      const width = (el: Element | undefined) => el?.getBoundingClientRect().width ?? 0;
      const tail = width(tagTail);
      const next = foldedCount(tagButtons.slice(0, tags.length).map(width), width(tagRow), PILL_GAP, TAG_ROWS, tail, width(moreButton) + PILL_GAP + tail);
      if (next === shown) return;
      shown = next;
      await tick();
    }
  }

  $effect(() => {
    void [tags, adding, expanded];
    untrack(fitTags);
  });

  // 칸 너비가 바뀌면 다시 잰다 (높이만 바뀐 것은 접기 결과라 넘긴다)
  $effect(() => {
    if (!tagRow) return;
    const row = tagRow;
    let width = row.getBoundingClientRect().width;
    const observer = new ResizeObserver(() => {
      const now = row.getBoundingClientRect().width;
      if (now === width) return;
      width = now;
      fitTags();
    });
    observer.observe(row);
    return () => observer.disconnect();
  });

  /** 누른 단추가 사라지면 포커스가 body 로 빠지므로, 그 단추에 포커스가 있었으면(키보드로 눌렀으면) 다음 자리로 옮긴다. */
  async function moveFocusFrom(button: HTMLElement, next: () => HTMLElement | undefined) {
    const had = document.activeElement === button;
    await tick();
    if (had) next()?.focus();
  }

  function expandTags(button: HTMLElement) {
    const first = shown;
    expanded = true;
    moveFocusFrom(button, () => tagButtons[first]);
  }

  function collapseTags(button: HTMLElement) {
    expanded = false;
    pinned = attachedKeys();
    moveFocusFrom(button, () => moreButton ?? tagTail);
  }

  /**
   * 새 태그 칸이 열린 채 태그 줄의 단추를 누르면 칸이 닫히지 않게 한다.
   * 닫히면 넓은 칸이 좁은 「+ 새 태그」 단추로 바뀌어 누르던 단추가 밀려나고, 그 누름이 빗나간다.
   */
  function keepAdding(e: MouseEvent) {
    if (adding) e.preventDefault();
  }

  /** 새 태그 칸을 닫고 치던 글자를 지운 뒤 「+ 새 태그」 단추로 포커스를 돌린다 (Enter 로 만들었거나 Esc 로 닫았을 때). */
  async function stopAdding() {
    adding = false;
    newChip = "";
    await tick();
    tagTail?.focus();
  }

  async function addChip(e: KeyboardEvent) {
    if (e.key !== "Enter" || e.isComposing || !newChip.trim()) return;
    // 저장할 것이 없으면(이미 붙은 이름) 바로 끝나 포커스가 「+ 새 태그」로 먼저 옮겨지고, 이 Enter 가 그 단추까지 눌러 칸이 다시 열린다
    e.preventDefault();
    const name = newChip.trim();
    if (!(await actions.attachChip(task, name))) return;
    fresh = [chipKey(name), ...fresh.filter((key) => key !== chipKey(name))];
    newChip = "";
    if (adding) stopAdding();
  }

  async function startAdding() {
    adding = true;
    await tick();
    tagTail?.focus();
  }
</script>

<svelte:window onkeydowncapture={onWindowKeydown} onclick={onWindowClick} />

<!-- 날짜 알약: 누르면 날짜 묶음 아래에 달력이 펼쳐진다. 비어 있으면(날짜 미정 · 하루짜리의 마감일) 점선 -->
{#snippet datePill(field: "start" | "due", text: string, empty: boolean)}
  <button type="button" class="pill" class:add={empty} data-popover-anchor class:open={open === field} aria-expanded={open === field} onclick={() => toggle(field)}>
    <Icon name={field === "start" ? "calendar" : "calendarDue"} size={15} />{text}
  </button>
{/snippet}

<!-- 시각 알약: 누르면 시간 목록(30분 단위 + 직접 입력)이 떠서 아래를 덮는다. 하루짜리의 종료 시각은 「~ 15:00」 처럼 아이콘 없이 -->
{#snippet timePill(which: "startTime" | "dueTime", emptyText: string, isEnd: boolean)}
  {@const value = which === "startTime" ? task.time : task.dueTime}
  <span class="anchor" data-popover-anchor>
    <button type="button" class="pill" class:add={!value} class:open={open === which} aria-expanded={open === which} onclick={() => toggle(which)}>
      {#if !isEnd}<Icon name="clock" size={15} />{/if}{value ? (isEnd ? `~ ${value}` : value) : emptyText}
    </button>
    {#if open === which}<TimePicker {value} min={which === "dueTime" && !multiDay ? task.time : ""} onpick={(time) => pickTime(which, time)} onclose={() => (open = null)} />{/if}
  </span>
{/snippet}

<!-- 시작일 · 마감일 달력. 바꿔 누르면 새로 열어서 그 날짜가 든 달부터 보여 준다. 마감의 「지우기」는 하루짜리로 되돌린다 -->
{#snippet datePicker(field: "start" | "due")}
  <div class="drawer" data-popover-anchor>
    {#key field}
      <DatePicker
        inline
        label={field === "start" ? "날짜 고르기" : "마감 고르기"}
        value={field === "start" ? task.start : multiDay ? task.due : ""}
        range={task.start ? { start: task.start, due: task.due } : undefined}
        clearable={field === "start" || multiDay}
        min={field === "due" ? task.start : ""}
        today={clock.today}
        weekFirst={prefs.weekFirst}
        holidayName={(date) => data.holidayName(date)}
        onpick={(date) => pickDate(field, field === "due" && date === "" ? task.start : date)}
      />
    {/key}
  </div>
{/snippet}

<header class="panel-head back">
  <IconButton icon="chevronLeft" title="뒤로 (Esc)" onclick={() => ui.closeTask()} />
  <span>{backLabel}</span>
  <span class="spacer"></span>
  <IconButton icon="trash" title="삭제 (Delete)" onclick={() => deleteAsk.task(task)} />
</header>

<div class="body">
  <div class="kinds" role="radiogroup" aria-label="분류">
    {#each KIND_OPTIONS as o (o.value)}
      {@const on = o.value === task.kind}
      <button type="button" role="radio" aria-checked={on} class:on class:event={o.value === Kind.KindEvent} onclick={() => actions.setKind(task, o.value)}>
        <Icon name={o.icon} size={16} />{o.label}
      </button>
    {/each}
  </div>

  <div class="title-row">
    <input
      class="title"
      bind:this={titleInput}
      value={task.title}
      placeholder="제목"
      autocomplete="off"
      spellcheck="false"
      onkeydown={blurOnEnter}
      onchange={(e) => save(e.currentTarget, { title: e.currentTarget.value }, task.title)}
    />
    <!-- 중요: 꺼져 있으면 점선 테두리, 켜면 옅은 보라 바탕 -->
    <button type="button" class="imp" class:on={task.important} role="switch" aria-checked={task.important} onclick={() => actions.update(task.id, { important: !task.important })}>중요</button>
  </div>

  <!-- 상태(업무에만) -->
  {#if !isEvent(task)}
    <div class="pills">
      <span class="anchor" data-popover-anchor>
        <button type="button" class="pill" title="상태" class:open={open === "status"} aria-expanded={open === "status"} onclick={() => toggle("status")}>
          <StatusIcon status={task.status} size={15} />{STATUS_LABEL[task.status]}<span class="chev"><Icon name="chevronDown" size={13} /></span>
        </button>
        {#if open === "status"}
          <ListMenu items={STATUS_OPTIONS} isSelected={(o) => o.value === task.status} onpick={(o) => pick({ status: o.value }, o.value !== task.status)}>
            {#snippet children(o)}<StatusIcon status={o.value} size={15} />{o.label}{/snippet}
          </ListMenu>
        {/if}
      </span>
    </div>
  {/if}
  {#if !isEvent(task) && task.status === Status.StatusHold}
    <label class="reason">
      <span>사유</span>
      <input
        value={task.holdReason}
        placeholder="멈춘 사유"
        autocomplete="off"
        onkeydown={blurOnEnter}
        onchange={(e) => save(e.currentTarget, { holdReason: e.currentTarget.value }, task.holdReason)}
      />
    </label>
  {/if}

  <!--
    날짜 미정: 점선 「날짜」 알약 하나뿐이다.
    하루짜리: 날짜 · 시작 시각 · 종료 시각(시작 시각이 있을 때) · 점선 「마감일」. 마감일에서 다른 날을 고르면 바로 기간이 된다.
    기간: 시작일 · 시작 시각, 줄을 바꿔 마감일 · 마감 시각. 종료 시각과 마감 시각은 같은 값(dueTime)이다.
  -->
  <div class="group-label">날짜</div>
  <div class="pills">
    {@render datePill("start", task.start ? dayLabel(task.start) : "날짜", !task.start)}
    {#if multiDay}
      {@render timePill("startTime", "시간", false)}
      <span class="break"></span>
      {@render datePill("due", `~ ${dayLabel(task.due)}`, false)}
      {@render timePill("dueTime", "시간", false)}
    {:else if task.start}
      {@render timePill("startTime", "시간", false)}
      {#if task.time || task.dueTime}{@render timePill("dueTime", "종료", true)}{/if}
      {@render datePill("due", "마감일", true)}
    {/if}
    <!-- 알림: 시작 시각(없으면 마감 시각)이 있을 때만. 그 시각 몇 분 전에 Windows 알림을 띄운다 -->
    {#if task.start && (task.time || task.dueTime)}
      <span class="break"></span>
      <span class="anchor" data-popover-anchor>
        <button type="button" class="pill" class:add={task.remind === REMIND_OFF} class:open={open === "remind"} aria-expanded={open === "remind"} onclick={() => toggle("remind")}>
          <Icon name="bell" size={15} />{task.remind === REMIND_OFF ? "알림" : remindLabel(task.remind)}
          {#if task.remind !== REMIND_OFF}<span class="chev"><Icon name="chevronDown" size={13} /></span>{/if}
        </button>
        {#if open === "remind"}
          <ListMenu items={REMIND_PRESETS} isSelected={(m) => m === task.remind} onpick={(m) => pick({ remind: m }, m !== task.remind)}>
            {#snippet children(m)}{remindLabel(m)}{/snippet}
            {#snippet footer()}
              <div class="custom-remind">
                <input
                  type="number"
                  min="1"
                  step="1"
                  placeholder="직접"
                  aria-label="알림 직접 설정"
                  bind:value={remindAmount}
                  onkeydown={(e) => e.key === "Enter" && !e.isComposing && setCustomRemind()}
                />
                <Segmented options={REMIND_UNITS} value={remindUnit} onchange={(unit) => (remindUnit = unit)} />
                <button type="button" class="set" disabled={customMinutes === null} onclick={setCustomRemind}>설정</button>
              </div>
            {/snippet}
          </ListMenu>
        {/if}
      </span>
    {/if}
  </div>
  {#if open === "start" || open === "due"}{@render datePicker(open)}{/if}

  <div class="group-label">반복</div>
  <div class="pills">
    <span class="anchor" data-popover-anchor>
      <button type="button" class="pill" class:add={repeat === Repeat.RepeatNone} class:open={open === "repeat"} aria-expanded={open === "repeat"} onclick={() => toggle("repeat")}>
        <Icon name="repeat" size={15} />{repeat === Repeat.RepeatNone ? "반복" : repeatLabel(repeat)}
        {#if repeat !== Repeat.RepeatNone}<span class="chev"><Icon name="chevronDown" size={13} /></span>{/if}
      </button>
      {#if open === "repeat"}
        <ListMenu items={REPEAT_OPTIONS} isSelected={(o) => o.value === repeat} onpick={(o) => pick({ repeat: o.value }, o.value !== repeat)}>
          {#snippet children(o)}{o.label}{/snippet}
        </ListMenu>
      {/if}
    </span>
  </div>

  <!--
    태그: 모든 태그를 늘어놓고 누르면 붙이고 다시 누르면 뗀다. 붙은 태그는 그 색의 옅은 바탕, 안 붙은 태그는 점선 · 흐린 글자(색 점은 그대로).
    두 줄을 넘으면 넘치는 알약은 자리를 차지하지 않게 감추고(너비는 잴 수 있게 남긴다) 「+N개」로 펼친다.
  -->
  <div class="group-label">태그</div>
  <div class="pills" bind:this={tagRow}>
    {#each tags as chip, i (chip.id)}
      {@const on = task.chipIds.includes(chip.id)}
      <button
        type="button"
        class="pill tag"
        class:add={!on}
        class:on
        class:folded={folded && i >= shown}
        style:--h={chip.hue}
        aria-pressed={on}
        title={chip.name}
        bind:this={tagButtons[i]}
        onmousedown={keepAdding}
        onclick={() => actions.toggleChip(task, chip.id)}
      >
        <i class="dot hue-dot"></i><span class="name">{chip.name}</span>
      </button>
    {/each}
    {#if folded}
      <button type="button" class="pill add" aria-expanded="false" bind:this={moreButton} onmousedown={keepAdding} onclick={(e) => expandTags(e.currentTarget)}>+{tags.length - shown}개</button>
    {/if}
    {#if adding}
      <input
        class="pill new-chip"
        bind:this={tagTail}
        bind:value={newChip}
        onkeydown={addChip}
        onblur={() => (adding = false)}
        placeholder="새 태그 이름"
        aria-label="새 태그 이름"
        autocomplete="off"
        spellcheck="false"
      />
    {:else}
      <button type="button" class="pill add" bind:this={tagTail} onclick={startAdding}><Icon name="plus" size={15} />새 태그</button>
    {/if}
    {#if expanded && shown < tags.length}
      <button type="button" class="pill add" aria-expanded="true" onmousedown={keepAdding} onclick={(e) => collapseTags(e.currentTarget)}>접기</button>
    {/if}
  </div>

  <div class="section">
    <Icon name="checklist" size={15} />체크리스트{#if progress.total} {progress.done}/{progress.total}{/if}
  </div>
  <ul class="lines">
    {#each task.checks as check (check.id)}
      <li>
        <label>
          <input type="checkbox" checked={check.done} onchange={(e) => toggleCheck(e.currentTarget, check)} />
          <span class:checked={check.done}>{check.text}</span>
        </label>
        <button type="button" class="remove" title="단계 지우기" aria-label="단계 지우기" onclick={() => actions.removeCheck(check.id)}>
          <Icon name="x" size={13} />
        </button>
      </li>
    {/each}
  </ul>
  <AddLine placeholder="단계 추가" onadd={(text) => actions.addCheck(task.id, text)} />

  <div class="section"><Icon name="note" size={15} />메모</div>
  <AddLine placeholder={isEvent(task) ? "메모 추가" : "오늘 한 일"} onadd={(text) => actions.addLog(task.id, text)} />
  <ul class="lines">
    {#each notes as note (note.id)}
      <li class="note">
        <time>{md(note.date)}</time>
        <span>{note.text}</span>
        <button type="button" class="remove" title="메모 지우기" aria-label="메모 지우기" onclick={() => actions.removeLog(note.id)}>
          <Icon name="x" size={13} />
        </button>
      </li>
    {/each}
  </ul>
</div>

<style>
  /*
    스크롤 막대는 숨긴다 (휠 · 키보드로는 스크롤된다). 달력을 펼쳐 길어질 때 막대(15px)가 생기면
    그만큼 칸이 좁아져 날짜 · 시각 줄이 줄바꿈된다. 최소 너비(PANEL_WIDTH.min)는 막대가 없는 폭으로 잰 값이다.
  */
  .body {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 0 20px 26px;
    scrollbar-width: none;
  }
  /* 분류: 칸 너비를 반씩 나눈 두 단추. 고른 쪽은 흰 바탕을 띄우고 보라 글자 */
  .kinds {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 4px;
    margin: 4px 0 14px;
    padding: 4px;
    border-radius: 12px;
    background: var(--fill);
  }
  .kinds button {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 7px;
    height: 36px;
    border-radius: 9px;
    font-size: 14px;
    line-height: 20px;
    color: var(--tx-3);
    transition:
      background 0.15s,
      color 0.15s;
  }
  .kinds button:hover:not(.on) {
    color: var(--tx-2);
  }
  .kinds .on {
    background: var(--surface);
    color: var(--ac);
    font-weight: 600;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.04),
      0 1px 3px rgb(0 0 0 / 0.09);
  }
  /* 일정을 고르면 청록 (빠른 입력의 업무 · 일정 단추와 같은 색) */
  .kinds .on.event {
    color: var(--ev);
  }
  .kinds button:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }
  /*
    제목 칸 + 중요 단추. 제목 칸의 안쪽 여백만큼 바깥 여백을 당겨서 글자 자리는 예전과 같다 (위 2px · 아래 12px).
    오른쪽은 「중요」 단추 끝이 아래 알약 줄 끝과 맞는다.
  */
  .title-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: -4px 0 6px -10px;
  }
  /* 제목: 평소엔 글자만, 마우스를 올리면 옅은 바탕, 고치는 중이면 테두리로 입력 칸임을 보여 준다 */
  .title {
    flex: 1;
    min-width: 0;
    padding: 6px 10px;
    border: 0;
    border-radius: 10px;
    outline: 0;
    background: none;
    font-size: 19px;
    font-weight: 700;
    line-height: 27px;
    transition: background-color 0.12s, box-shadow 0.12s;
  }
  .title:hover {
    background: var(--fill);
  }
  .title:focus {
    background: var(--surface);
    box-shadow: inset 0 0 0 1.5px var(--ac);
  }

  /*
    속성 알약 묶음. 알약을 감싼 .anchor 는 상자를 만들지 않아(display: contents) 알약끼리 한 줄로 흐르고,
    목록 · 시간 목록은 이 묶음을 기준으로 뜬다. 그래서 줄바꿈된 알약의 목록도 칸 밖으로 나가지 않는다.
  */
  .pills {
    position: relative;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  .anchor {
    display: contents;
  }
  /* 기간의 마감일을 다음 줄로 보낸다 */
  .break {
    flex-basis: 100%;
    height: 0;
  }
  .group-label {
    margin: 16px 0 8px;
    font-size: 12px;
    line-height: 16px;
    color: var(--tx-3);
  }
  /* 알약: 값이 있으면 흰 바탕에 실선, 비어 있으면(누르면 정함) 점선과 흐린 글자. 올리면 옅은 바탕, 펼치면 보라 테두리 */
  .pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    /* 홀수 높이: 한글 글자(11px)의 위아래 여백이 같아진다 */
    height: 31px;
    padding: 0 11px;
    border: 1px solid var(--fill-strong);
    border-radius: 16px;
    background: var(--surface);
    font-size: 13px;
    line-height: 18px;
    white-space: nowrap;
    transition: background-color 0.12s, border-color 0.12s;
  }
  .pill.add {
    border-style: dashed;
    color: var(--tx-3);
  }
  .pill:hover {
    background: var(--fill);
  }
  .pill.open {
    border-color: var(--ac);
  }
  .pill:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }
  .chev {
    display: grid;
    margin-right: -2px;
    color: var(--tx-3);
  }
  /* 「중요」 단추: 꺼짐은 값 없는 알약(.pill.add)처럼 점선, 켜짐은 옅은 보라. 굵기는 같게 두어 눌러도 폭이 그대로다 */
  .imp {
    flex: none;
    height: 27px;
    padding: 0 10px;
    border: 1px dashed var(--fill-strong);
    border-radius: 14px;
    font-size: 13px;
    font-weight: 600;
    line-height: 18px;
    color: var(--tx-3);
    white-space: nowrap;
    transition: background-color 0.12s, color 0.12s;
  }
  .imp:hover {
    background: var(--fill);
  }
  .imp.on {
    border-style: solid;
    border-color: transparent;
    background: var(--ac-soft);
    color: var(--ac);
  }
  .imp:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }
  /* 시간 목록은 묶음 가운데 아래 (기본값은 기준 칸 아래 12px) */
  .pills :global(.time-picker) {
    top: calc(100% + 6px);
  }
  .drawer {
    margin-top: 8px;
  }
  /* 멈춘 사유: 상태 묶음 아래의 입력 칸 */
  .reason {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 36px;
    margin-top: 8px;
    padding: 0 12px;
    border-radius: 10px;
    background: var(--fill);
    font-size: 13px;
  }
  .reason span {
    flex: none;
    color: var(--tx-3);
  }
  .reason input {
    flex: 1;
    min-width: 0;
    height: 100%;
    border: 0;
    outline: 0;
    background: none;
    font-size: 13px;
  }
  .reason:focus-within {
    box-shadow: inset 0 0 0 1.5px var(--ac);
    background: var(--surface);
  }
  /* 오른쪽 칸을 좁혔을 때: 양옆 여백을 줄인다 */
  @container inspector (max-width: 290px) {
    .body {
      padding: 0 14px 24px;
    }
  }

  /* 붙은 태그: 그 태그 색의 옅은 바탕 (tokens.css 의 .hue-soft 와 같은 색. 알약 바탕 규칙이 더 구체적이라 여기서 다시 적는다) */
  .tag.on,
  .tag.on:hover {
    border-color: transparent;
    background: oklch(0.93 0.05 var(--h));
    color: oklch(0.36 0.09 var(--h));
  }
  /* 긴 이름은 칸 폭에서 말줄임 (전체 이름은 title) */
  .tag {
    max-width: 100%;
  }
  .tag .name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* 접혀서 감춘 태그: 자리는 차지하지 않고 너비는 잴 수 있게 남긴다 */
  .tag.folded {
    position: absolute;
    top: 0;
    left: 0;
    visibility: hidden;
  }
  .dot {
    flex: none;
    width: 9px;
    height: 9px;
    border-radius: 50%;
  }
  /* 새 태그 이름 칸: 알약 모양 그대로, 고치는 중이라 보라 테두리 */
  .new-chip,
  .new-chip:hover {
    background: var(--surface);
  }
  .new-chip {
    width: 128px;
    padding: 0 12px;
    border-color: var(--ac);
    outline: 0;
    color: var(--tx);
  }
  .new-chip:focus-visible {
    outline: 0;
  }
  .new-chip::placeholder {
    color: var(--tx-3);
  }
  /* 알림 직접 설정: 숫자 · 단위 · 설정이 한 줄. 높이는 단위 고르기(Segmented)에 맞춘다 */
  .custom-remind {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 1px;
    --segment-pad: 10px;
  }
  .custom-remind input {
    width: 58px;
    height: 38px;
    padding: 0 10px;
    border: 0;
    border-radius: var(--r-md);
    outline: 0;
    background: var(--fill);
    font-size: 13.5px;
    appearance: textfield;
  }
  .custom-remind input::-webkit-inner-spin-button {
    appearance: none;
  }
  .custom-remind input::placeholder {
    color: var(--tx-3);
  }
  .custom-remind .set {
    height: 38px;
    padding: 0 13px;
    border-radius: var(--r-md);
    background: var(--ac);
    color: #fff;
    font-size: 13.5px;
    font-weight: 600;
    white-space: nowrap;
  }
  .custom-remind .set:disabled {
    background: var(--fill);
    color: var(--tx-3);
    font-weight: 500;
  }

  /* 체크리스트 · 메모의 머리. 위 속성 목록과는 흐린 구분선으로 나눈다 */
  .section {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 18px 0 6px;
    padding-top: 18px;
    border-top: 1px solid var(--line-soft);
    font-size: 12.5px;
    font-weight: 600;
    color: var(--tx-3);
  }

  /* 체크리스트 · 메모의 한 줄. 지우기 버튼은 마우스를 올리거나 키보드로 옮겨 갔을 때만 보인다 */
  .lines {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .lines li {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 38px;
  }
  .lines label {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 12px;
    cursor: pointer;
  }
  .lines input[type="checkbox"] {
    flex: none;
    width: 17px;
    height: 17px;
    margin: 0;
    accent-color: var(--green);
  }
  .checked {
    text-decoration: line-through;
    color: var(--tx-3);
  }
  .note {
    align-items: baseline;
    padding: 7px 0;
  }
  .note time {
    flex: none;
    width: 44px;
    font-size: 13px;
    color: var(--tx-3);
  }
  .note span {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .remove {
    flex: none;
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 7px;
    color: var(--tx-3);
    opacity: 0;
  }
  .lines li:hover .remove,
  .remove:focus-visible {
    opacity: 1;
  }
  .remove:hover {
    background: var(--fill);
    color: var(--red);
  }
</style>
