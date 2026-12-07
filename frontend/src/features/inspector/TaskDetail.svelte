<!--
  업무 한 건의 상세. 칸을 고치면 바로 저장된다 (글 칸은 Enter 를 누르거나 칸을 벗어날 때).
  맨 위의 두 단추로 분류(업무 · 일정)를 고른다. 상태는 업무에만 있어서 일정이면 「상태」 줄을 감춘다.
  속성은 「아이콘 · 이름 · 값」 줄로 놓는다. 분류 · 상태 · 우선순위 · 시각 · 반복 · 칩은 값을 누르면 그 아래에 목록이 떠서 다른 줄을 덮고,
  날짜 달력은 오른쪽 칸 너비를 거의 다 써서 떠 있으면 칸 밖으로 잘리므로 그 줄 아래에 펼친다.
  하루짜리는 「날짜」 한 줄(날짜, 시작 ~ 종료 시각, + 마감), 기간이면 「시작」 · 「마감」 두 줄(각각 날짜와 시각)이다.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { Kind, Repeat, Status, type Task, type TaskPatch } from "$lib/api";
  import { md, toDate, weekdayName, type ISODate } from "$lib/core/dates";
  import { checkProgress, editedRange, isEvent, shiftedEndTime, STATUS_LABEL } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import AddLine from "$lib/ui/AddLine.svelte";
  import ChipPill from "$lib/ui/ChipPill.svelte";
  import ConfirmButton from "$lib/ui/ConfirmButton.svelte";
  import DatePicker from "$lib/ui/DatePicker.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import ListMenu from "$lib/ui/ListMenu.svelte";
  import PriorityIcon from "$lib/ui/PriorityIcon.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";
  import TimePicker from "$lib/ui/TimePicker.svelte";
  import { PRIORITY_OPTIONS, priorityColor, priorityOption } from "$lib/ui/priority";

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
    { value: Kind.KindTask, label: "업무", icon: "checkCircle" },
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
  type Open = "status" | "priority" | "repeat" | "chips" | "start" | "due" | "startTime" | "dueTime";
  let open = $state<Open | null>(null);

  const multiDay = $derived(task.start !== "" && task.start !== task.due);
  const attached = $derived(data.chips.filter((chip) => task.chipIds.includes(chip.id)));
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

  /** 목록 · 달력이 펼쳐져 있을 때의 Esc 는 그것만 접는다. 상세를 닫는 Esc 보다 먼저 받는다. */
  function onWindowKeydown(e: KeyboardEvent) {
    if (!open || e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    open = null;
  }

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

  async function addChip(e: KeyboardEvent) {
    if (e.key !== "Enter" || e.isComposing || !newChip.trim()) return;
    if (await actions.attachChip(task, newChip.trim())) newChip = "";
  }
</script>

<svelte:window onkeydowncapture={onWindowKeydown} onclick={onWindowClick} />

<!--
  날짜 단추: 누르면 그 줄 아래에 달력이 펼쳐진다.
  폭은 가장 긴 날짜(두 자리 월 · 일)에 맞춰 고정한다. 그래야 「시작」 · 「마감」 줄의 시각 단추가 위아래로 맞는다.
-->
{#snippet dateButton(field: "start" | "due")}
  <button type="button" class="value date" data-popover-anchor class:empty={!task.start} class:open={open === field} aria-expanded={open === field} onclick={() => toggle(field)}>
    <span>{task.start ? dayLabel(field === "start" ? task.start : task.due) : "날짜 미정"}</span>
    <span class="sizer" aria-hidden="true">12월 30일 (목)</span>
  </button>
{/snippet}

<!-- 시각 단추: 누르면 바로 아래에 시간 목록(30분 단위 + 직접 입력)이 떠서 다른 줄을 덮는다 -->
{#snippet timeButton(which: "startTime" | "dueTime")}
  {@const value = which === "startTime" ? task.time : task.dueTime}
  <span class="anchor time" data-popover-anchor>
    <button type="button" class="value" class:empty={!value} class:open={open === which} aria-expanded={open === which} onclick={() => toggle(which)}>
      {value || (multiDay ? "시간" : which === "startTime" ? "시작" : "종료")}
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
  <ConfirmButton icon="trash" title="삭제" onconfirm={() => actions.remove(task)} />
</header>

<div class="body">
  <div class="kinds" role="radiogroup" aria-label="분류">
    {#each KIND_OPTIONS as o (o.value)}
      {@const on = o.value === task.kind}
      <button type="button" role="radio" aria-checked={on} class:on onclick={() => actions.setKind(task, o.value)}>
        <Icon name={o.icon} size={16} />{o.label}
      </button>
    {/each}
  </div>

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

  <!-- 속성 목록: 아이콘 · 이름 · 값. 값을 누르면 목록이 뜨거나(상태 · 우선순위 · 반복 · 칩) 이 칸 안에 달력 · 시간 목록이 펼쳐진다 -->
  <div class="props">
    <!-- 상태는 업무에만 있다 -->
    {#if !isEvent(task)}
      <Icon name="status" />
      <span class="name">상태</span>
      <span class="anchor" data-popover-anchor>
        <button type="button" class="value" class:open={open === "status"} aria-expanded={open === "status"} onclick={() => toggle("status")}>
          <StatusIcon status={task.status} size={15} />{STATUS_LABEL[task.status]}
        </button>
        {#if open === "status"}
          <ListMenu items={STATUS_OPTIONS} isSelected={(o) => o.value === task.status} onpick={(o) => pick({ status: o.value }, o.value !== task.status)}>
            {#snippet children(o)}<StatusIcon status={o.value} size={15} />{o.label}{/snippet}
          </ListMenu>
        {/if}
      </span>
    {/if}
    {#if !isEvent(task) && task.status === Status.StatusHold}
      <span></span>
      <span class="name">사유</span>
      <input
        class="field"
        value={task.holdReason}
        placeholder="멈춘 사유"
        autocomplete="off"
        onkeydown={blurOnEnter}
        onchange={(e) => save(e.currentTarget, { holdReason: e.currentTarget.value }, task.holdReason)}
      />
    {/if}

    <Icon name="priority" />
    <span class="name">우선순위</span>
    <span class="anchor" data-popover-anchor>
      <button type="button" class="value" class:open={open === "priority"} aria-expanded={open === "priority"} onclick={() => toggle("priority")}>
        <span class="prio" style:--prio-color={priorityColor(task.priority)}><PriorityIcon value={task.priority} size={15} /></span>{priorityOption(task.priority).label}
      </button>
      {#if open === "priority"}
        <ListMenu items={PRIORITY_OPTIONS} isSelected={(o) => o.value === task.priority} onpick={(o) => pick({ priority: o.value }, o.value !== task.priority)}>
          {#snippet children(o)}<span class="prio" style:--prio-color={priorityColor(o.value)}><PriorityIcon value={o.value} size={15} /></span>{o.label}{/snippet}
        </ListMenu>
      {/if}
    </span>

    <!--
      날짜 미정: 「날짜」 한 줄뿐이다.
      하루짜리: 「날짜」 · 「시간」(시작 ~ 종료) · 「마감 추가」 세 줄. 마감 추가에서 다른 날을 고르면 바로 기간 모양이 된다.
      기간: 「시작」 · 「마감」 두 줄에 각각 날짜와 시각. 종료 시각과 마감 시각은 같은 값(dueTime)이다.
    -->
    {#if multiDay}
      <Icon name="calendar" />
      <span class="name">시작</span>
      <span class="line">
        {@render dateButton("start")}
        {@render timeButton("startTime")}
      </span>
      {#if open === "start"}{@render datePicker("start")}{/if}

      <Icon name="calendarDue" />
      <span class="name">마감</span>
      <span class="line">
        {@render dateButton("due")}
        {@render timeButton("dueTime")}
      </span>
      {#if open === "due"}{@render datePicker("due")}{/if}
    {:else}
      <Icon name="calendar" />
      <span class="name">날짜</span>
      <span class="line">{@render dateButton("start")}</span>
      {#if open === "start"}{@render datePicker("start")}{/if}
      {#if task.start}
        <Icon name="clock" />
        <span class="name">시간</span>
        <span class="line">
          {@render timeButton("startTime")}
          <span class="tilde">~</span>
          {@render timeButton("dueTime")}
        </span>
        <button type="button" class="add-due" data-popover-anchor class:open={open === "due"} aria-expanded={open === "due"} onclick={() => toggle("due")}>
          <Icon name="plus" />
          <span>마감 추가</span>
        </button>
        {#if open === "due"}{@render datePicker("due")}{/if}
      {/if}
    {/if}

    <Icon name="repeat" />
    <span class="name">반복</span>
    <span class="anchor" data-popover-anchor>
      <button type="button" class="value" class:empty={task.repeat === Repeat.RepeatNone} class:open={open === "repeat"} aria-expanded={open === "repeat"} onclick={() => toggle("repeat")}>
        {repeatLabel(task.repeat)}
      </button>
      {#if open === "repeat"}
        <ListMenu items={REPEAT_OPTIONS} isSelected={(o) => o.value === task.repeat} onpick={(o) => pick({ repeat: o.value }, o.value !== task.repeat)}>
          {#snippet children(o)}{o.label}{/snippet}
        </ListMenu>
      {/if}
    </span>

    <Icon name="tag" />
    <span class="name">칩</span>
    <!-- 붙은 칩만 보이고, + 를 누르면 모든 칩을 켜고 끄는 목록과 새 칩 칸이 뜬다 -->
    <span class="anchor chips" data-popover-anchor>
      {#each attached as chip (chip.id)}
        <ChipPill hue={chip.hue}>{chip.name}</ChipPill>
      {/each}
      <IconButton icon="plus" title="칩 붙이기" size={25} iconSize={13} active={open === "chips"} onclick={() => toggle("chips")} />
      {#if open === "chips"}
        <ListMenu items={data.chips} multiple isSelected={(chip) => task.chipIds.includes(chip.id)} onpick={(chip) => actions.toggleChip(task, chip.id)}>
          {#snippet children(chip)}<i class="dot hue-dot" style:--h={chip.hue}></i>{chip.name}{/snippet}
          {#snippet footer()}
            <input class="new-chip" bind:value={newChip} onkeydown={addChip} placeholder="새 칩 이름 + Enter" autocomplete="off" spellcheck="false" />
          {/snippet}
        </ListMenu>
      {/if}
    </span>
  </div>

  <div class="section">
    <Icon name="checklist" size={15} />체크리스트 {progress.done}/{progress.total}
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
  <AddLine placeholder="오늘 한 일" onadd={(text) => actions.addLog(task.id, text)} />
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
  .kinds button:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 1px;
  }
  .title {
    width: 100%;
    padding: 2px 0 12px;
    border: 0;
    outline: 0;
    background: none;
    font-size: 19px;
    font-weight: 700;
  }

  /* 속성 목록: 아이콘 · 이름 · 값 세 칸. 펼친 달력 · 시간 목록(.drawer)은 세 칸을 가로지른다 */
  .props {
    display: grid;
    grid-template-columns: 18px 62px minmax(0, 1fr);
    align-items: center;
    column-gap: 8px;
    row-gap: 2px;
  }
  .props > :global(svg) {
    color: var(--tx-3);
  }
  .name {
    font-size: 13px;
    color: var(--tx-3);
    white-space: nowrap;
  }
  .anchor {
    position: relative;
  }
  /* 값: 바탕 없이 글자만. 마우스를 올리거나 펼치면 글자가 보라색이 된다. 글자가 이름 칸과 줄 맞게 안쪽 여백만큼 왼쪽으로 당긴다 */
  .value {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    max-width: 100%;
    height: 34px;
    margin-left: -9px;
    padding: 0 9px;
    border-radius: 9px;
    font-size: 13.5px;
    white-space: nowrap;
  }
  .value.empty {
    color: var(--tx-3);
  }
  /* 빈 값(흐린 글자)도 올리거나 펼치면 보라색이 되게 .empty 뒤에 둔다 */
  .value:hover,
  .value.open {
    color: var(--ac);
  }
  /* 날짜 글자와 보이지 않는 가장 긴 날짜를 같은 칸에 겹쳐 둬서, 단추 폭이 늘 긴 쪽에 맞는다 */
  .date {
    display: inline-grid;
    justify-items: start;
  }
  .date > span {
    grid-area: 1 / 1;
  }
  .sizer {
    visibility: hidden;
  }
  .prio {
    display: grid;
    color: var(--prio-color);
  }
  .drawer {
    grid-column: 1 / -1;
  }
  /*
    시간 목록은 단추 바로 아래, 단추의 오른쪽 끝에 맞춰 띄운다.
    시각 단추는 줄의 오른쪽에 있어서 왼쪽 끝에 맞추면 목록(124 ~ 170px)이 패널 밖으로 나가 잘린다.
  */
  .time :global(.time-picker) {
    top: calc(100% + 4px);
    left: auto;
    right: 0;
    transform: none;
  }
  /* 한 줄에 값 단추가 여럿(날짜 · 시각)일 때: 줄 전체를 안쪽 여백만큼 당기고 단추끼리는 붙인다 */
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    margin-left: -9px;
  }
  .line .value {
    margin-left: 0;
  }
  /*
    「마감 추가」: 바탕 없이 글자색만 바뀐다 (올리거나 펼치면 보라).
    + 는 위 줄 아이콘과, 글자는 이름 칸과 맞는다 (아이콘 17px + 간격 9px = 아이콘 칸 18px + 칸 사이 8px).
  */
  .add-due {
    grid-column: 1 / -1;
    justify-self: start;
    display: inline-flex;
    align-items: center;
    gap: 9px;
    height: 34px;
    font-size: 13px;
    white-space: nowrap;
    color: var(--tx-3);
  }
  .add-due:hover,
  .add-due.open,
  /* 칩의 + 도 값과 같이 바탕 없이 글자색만 (IconButton 은 다른 화면과 함께 쓰므로 여기서만 바꾼다) */
  .chips :global(.icon-button:hover),
  .chips :global(.icon-button.active) {
    background: none;
    color: var(--ac);
  }
  .tilde {
    padding: 0 1px;
    color: var(--tx-3);
  }
  .field {
    min-width: 0;
    height: 34px;
    margin-left: -9px;
    padding: 0 9px;
    border: 0;
    border-radius: 9px;
    outline: 0;
    background: none;
    font-size: 13.5px;
  }
  .field:hover,
  .field:focus {
    background: var(--fill);
  }
  /* 오른쪽 칸을 좁혔을 때: 양옆 여백을 줄인다 */
  @container inspector (max-width: 290px) {
    .body {
      padding: 0 14px 24px;
    }
  }

  /* 칩: 붙은 칩만 보이고 + 로 목록을 연다 */
  .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 5px;
    padding: 5px 0;
  }
  /* 칩 칸은 오른쪽 칸의 오른쪽 끝까지 닿아 있으므로, 목록을 오른쪽 끝에 맞춰 왼쪽으로 펼친다 (왼쪽에 맞추면 칸 밖으로 넘친다) */
  .chips :global(.list-menu) {
    left: auto;
    right: 0;
  }
  .dot {
    flex: none;
    width: 9px;
    height: 9px;
    border-radius: 50%;
  }
  /* 입력 칸의 기본 너비가 목록을 넓히지 않게, 너비는 목록(칩 이름들)을 따른다 */
  .new-chip {
    flex: none;
    width: 0;
    min-width: calc(100% - 2px);
    height: 32px;
    margin: 0 1px;
    padding: 0 9px;
    border: 0;
    border-radius: var(--r-sm);
    outline: 0;
    background: var(--fill);
    font-size: 13px;
  }
  .new-chip::placeholder {
    color: var(--tx-3);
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
