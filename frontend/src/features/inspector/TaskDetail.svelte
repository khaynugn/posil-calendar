<!--
  업무 한 건의 상세. 칸을 고치면 바로 저장된다 (글 칸은 Enter 를 누르거나 칸을 벗어날 때).
  날짜는 하루짜리가 기본이라 날짜 하나만 보이고, 「+ 마감일」을 눌러야 기간이 된다. 날짜를 누르면 이 칸 안에 작은 달력이 펼쳐진다.
  시작 시각은 날짜 옆 「+ 시간」으로 고른다 (날짜가 있을 때만).
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { Repeat, Status, type Task, type TaskPatch } from "$lib/api";
  import { diffDays, md, toDate, weekdayName, type ISODate } from "$lib/core/dates";
  import { checkProgress, editedRange, STATUS_LABEL } from "$lib/core/tasks";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui } from "$lib/state/ui.svelte";
  import AddLine from "$lib/ui/AddLine.svelte";
  import ConfirmButton from "$lib/ui/ConfirmButton.svelte";
  import DatePicker from "$lib/ui/DatePicker.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import Segmented from "$lib/ui/Segmented.svelte";
  import StatusIcon from "$lib/ui/StatusIcon.svelte";
  import TimePicker from "$lib/ui/TimePicker.svelte";
  import { PRIORITY_OPTIONS } from "$lib/ui/priority";

  interface Props {
    task: Task;
  }
  let { task }: Props = $props();

  const STATUS_OPTIONS = [Status.StatusTodo, Status.StatusDoing, Status.StatusHold, Status.StatusDone].map((value) => ({
    value,
    label: STATUS_LABEL[value] ?? "",
  }));

  // 반복이 켜진 건을 끝내거나 그 기한이 지나면 다음 건이 생기고, 반복 표시는 그 건으로 넘어간다 (internal/domain/repeat.go).
  const REPEAT_OPTIONS = [
    { value: Repeat.RepeatNone, label: "없음" },
    { value: Repeat.RepeatDaily, label: "매일" },
    { value: Repeat.RepeatWeekly, label: "매주" },
    { value: Repeat.RepeatMonthly, label: "매월" },
    { value: Repeat.RepeatYearly, label: "매년" },
  ];

  let titleInput: HTMLInputElement | undefined = $state();
  let newChip = $state("");
  /** 달력 · 시간 목록을 펼친 칸 */
  let picking = $state<"start" | "due" | "time" | null>(null);

  const multiDay = $derived(task.start !== "" && task.start !== task.due);
  const progress = $derived(checkProgress(task));
  // 메모는 최근 것이 위로 온다. 상태 변경처럼 프로그램이 남긴 기록은 여기에 보여 주지 않는다.
  const notes = $derived(task.logs.filter((log) => !log.auto).reverse());
  const monthDay = (s: ISODate) => {
    const d = toDate(s);
    return `${d.getMonth() + 1}월 ${d.getDate()}일`;
  };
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

  /** 같은 칸을 다시 누르면 달력 · 시간 목록을 접는다. */
  function togglePicker(field: "start" | "due" | "time") {
    picking = picking === field ? null : field;
  }

  /** 달력에서 날짜를 골랐을 때. 시작일의 「지우기」(빈 글자)는 날짜 미정으로 만든다. */
  function pickDate(field: "start" | "due", value: ISODate | "") {
    picking = null;
    const next = editedRange(task, field, value);
    if (next.start !== task.start || next.due !== task.due) actions.setRange(task.id, next);
  }

  /** 시간 목록에서 골랐을 때. 「지우기」(빈 글자)는 시각을 지운다. */
  function pickTime(value: string) {
    picking = null;
    if (value !== task.time) actions.update(task.id, { time: value });
  }

  /** 달력이 펼쳐져 있을 때의 Esc 는 달력만 접는다. 상세를 닫는 Esc 보다 먼저 받는다. */
  function onWindowKeydown(e: KeyboardEvent) {
    if (!picking || e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    picking = null;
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

<svelte:window onkeydowncapture={onWindowKeydown} />

<header class="panel-head back">
  <IconButton icon="chevronLeft" title="뒤로 (Esc)" onclick={() => ui.closeTask()} />
  <span>{backLabel}</span>
  <span class="spacer"></span>
  <ConfirmButton icon="trash" title="삭제" onconfirm={() => actions.remove(task)} />
</header>

<div class="body">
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

  <div class="prop">
    <Icon name="checkCircle" />
    <Segmented options={STATUS_OPTIONS} value={task.status} onchange={(status) => actions.update(task.id, { status })}>
      {#snippet option(o, selected)}
        <StatusIcon status={o.value} />{#if selected}{o.label}{/if}
      {/snippet}
    </Segmented>
  </div>
  {#if task.status === Status.StatusHold}
    <div class="prop">
      <span></span>
      <input
        class="field wide"
        value={task.holdReason}
        placeholder="멈춘 사유"
        autocomplete="off"
        onkeydown={blurOnEnter}
        onchange={(e) => save(e.currentTarget, { holdReason: e.currentTarget.value }, task.holdReason)}
      />
    </div>
  {/if}
  <div class="prop">
    <Icon name="flag" />
    <Segmented options={PRIORITY_OPTIONS} value={task.priority} onchange={(priority) => actions.update(task.id, { priority })} />
  </div>

  <div class="prop">
    <Icon name="calendar" />
    <!-- 기간이면 칸이 좁아 한 줄에 다 들어가지 않으므로 「부터」 · 「까지」 두 줄로 놓는다 -->
    <div class="dates">
      <div class="line">
        <button type="button" class="date" class:open={picking === "start"} aria-expanded={picking === "start"} title={multiDay ? "시작일 고르기" : "날짜 고르기"} onclick={() => togglePicker("start")}>
          {task.start ? `${monthDay(task.start)} (${weekdayName(task.start)})` : "날짜 없음"}
        </button>
        {#if task.start && task.time}
          <button type="button" class="date" class:open={picking === "time"} aria-expanded={picking === "time"} title="시간 고르기" onclick={() => togglePicker("time")}>
            {task.time}
          </button>
        {:else if task.start}
          <button type="button" class="add-due" class:open={picking === "time"} aria-expanded={picking === "time"} onclick={() => togglePicker("time")}>+ 시간</button>
        {/if}
        {#if multiDay}
          <span class="word">부터</span>
        {:else if task.start}
          <button type="button" class="add-due" class:open={picking === "due"} aria-expanded={picking === "due"} onclick={() => togglePicker("due")}>+ 마감일</button>
        {/if}
      </div>
      {#if multiDay}
        <div class="line">
          <button type="button" class="date" class:open={picking === "due"} aria-expanded={picking === "due"} title="마감일 고르기" onclick={() => togglePicker("due")}>
            {monthDay(task.due)} ({weekdayName(task.due)})
          </button>
          <span class="word">까지 · {diffDays(task.start, task.due) + 1}일</span>
          <IconButton icon="x" title="마감일 빼기 (하루짜리로)" size={26} iconSize={13} onclick={() => pickDate("due", task.start)} />
        </div>
      {/if}
    </div>
  </div>
  {#if picking === "time"}
    <TimePicker inline value={task.time} onpick={pickTime} />
  {:else if picking}
    <!-- 오른쪽 칸은 스크롤되는 좁은 칸이라 떠 있는 달력은 잘린다. 칸 안에 펼친다.
         시작일 · 마감일 칸을 바꿔 누르면 새로 열어서 그 날짜가 든 달부터 보여 준다 -->
    {#key picking}
    {@const field = picking === "due" ? "due" : "start"}
    <DatePicker
      inline
      label={field === "start" ? "시작일 고르기" : "마감일 고르기"}
      value={field === "start" ? task.start : multiDay ? task.due : ""}
      range={task.start ? { start: task.start, due: task.due } : undefined}
      clearable={field === "start"}
      today={clock.today}
      weekFirst={prefs.weekFirst}
      holidayName={(date) => data.holidayName(date)}
      onpick={(date) => pickDate(field, date)}
    />
    {/key}
  {/if}

  <div class="prop">
    <Icon name="repeat" />
    <Segmented options={REPEAT_OPTIONS} value={task.repeat} onchange={(repeat) => actions.update(task.id, { repeat })} />
  </div>

  <div class="prop">
    <Icon name="tag" />
    <div class="chips">
      {#each data.chips as chip (chip.id)}
        {@const on = task.chipIds.includes(chip.id)}
        <button type="button" class="chip" class:hue-soft={on} style:--h={chip.hue} aria-pressed={on} onclick={() => actions.toggleChip(task, chip.id)}>
          {chip.name}
        </button>
      {/each}
      <input class="new-chip" bind:value={newChip} onkeydown={addChip} placeholder="+ 새 칩" autocomplete="off" spellcheck="false" />
    </div>
  </div>

  <div class="section">
    체크리스트 {progress.done}/{progress.total}
    <span class="progress"><i style:width="{progress.percent}%"></i></span>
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

  <div class="section">메모</div>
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
  .body {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 0 26px 26px;
  }
  .title {
    width: 100%;
    padding: 2px 0 14px;
    border: 0;
    outline: 0;
    background: none;
    font-size: 21px;
    font-weight: 700;
  }

  /* 속성 한 줄: 왼쪽에 아이콘, 오른쪽에 값 */
  .prop {
    display: grid;
    grid-template-columns: 36px minmax(0, 1fr);
    align-items: center;
    min-height: 48px;
  }
  .prop > :global(svg) {
    color: var(--tx-3);
  }
  /* 고르는 버튼 줄은 내용 너비만큼만 차지한다 (그대로 두면 칸 끝까지 늘어난다) */
  .prop > :global(.segmented) {
    justify-self: start;
  }
  .field {
    min-width: 0;
    height: 34px;
    padding: 0 8px;
    border: 0;
    border-radius: 10px;
    outline: 0;
    background: none;
    font-size: 14px;
  }
  .field:hover,
  .field:focus {
    background: var(--fill);
  }
  .field.wide {
    width: 100%;
  }
  /* 날짜: 옅은 칸 모양의 버튼. 기간이면 「시작일 부터」 · 「마감일 까지 · 날 수 · 빼기」 두 줄이다 */
  .dates {
    display: grid;
    gap: 6px;
    padding: 7px 0;
    color: var(--tx-3);
  }
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }
  .date,
  .add-due {
    height: 34px;
    padding: 0 12px;
    border-radius: 10px;
    font-size: 14px;
    white-space: nowrap;
  }
  .date {
    background: var(--fill);
    color: var(--tx);
    font-weight: 500;
  }
  .date:hover {
    background: var(--fill-strong);
  }
  .add-due {
    padding: 0 10px;
    font-size: 13px;
  }
  .add-due:hover {
    background: var(--fill);
    color: var(--tx-2);
  }
  .date.open,
  .add-due.open {
    background: var(--ac-soft);
    color: var(--ac);
    box-shadow: inset 0 0 0 1.5px oklch(0.6 0.19 285 / 0.35);
  }
  .word {
    font-size: 13px;
    white-space: nowrap;
  }
  /* 오른쪽 칸을 좁혔을 때: 양옆 여백과 고르는 버튼의 안쪽 여백을 줄여 상태 버튼 줄이 잘리지 않게 한다 */
  @container inspector (max-width: 330px) {
    .body {
      padding: 0 16px 26px;
      --segment-pad: 8px;
    }
  }

  /* 칩: 붙은 것은 색이 차고, 안 붙은 것은 테두리만 있다 */
  .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 7px;
    padding: 12px 0;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    height: 24px;
    padding: 0 10px;
    border-radius: 99px;
    font-size: 12.5px;
    font-weight: 500;
    white-space: nowrap;
  }
  .chip:not(.hue-soft) {
    color: var(--tx-3);
    box-shadow: inset 0 0 0 1px var(--fill-strong);
  }
  .new-chip {
    width: 74px;
    height: 24px;
    border: 0;
    outline: 0;
    background: none;
    font-size: 13px;
  }
  .new-chip::placeholder {
    color: var(--tx-3);
  }

  .section {
    display: flex;
    align-items: center;
    gap: 12px;
    margin: 28px 0 8px;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--tx-3);
  }
  .progress {
    flex: 1;
    height: 4px;
    border-radius: 2px;
    background: var(--fill-strong);
    overflow: hidden;
  }
  .progress i {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: var(--green);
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
