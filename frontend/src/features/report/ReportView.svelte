<!--
  업무 보고: 기간 안에 한 일을 글로 뽑는다. 글은 그 자리에서 고쳐서 복사하거나 파일로 저장할 수 있다.
  고친 글은 데이터가 바뀌어도(다른 창에서 업무를 추가하는 등) 그대로 둔다.
  기간 · 묶는 방식 · 형식을 바꾸거나 「다시 만들기」를 누르면 글을 새로 만든다 (그때 고친 내용은 사라진다).
-->
<script lang="ts">
  import { weekStart, yymmdd } from "$lib/core/dates";
  import { buildReport, type ReportGroup, type ReportRange } from "$lib/core/report";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import Button from "$lib/ui/Button.svelte";
  import ChipPill from "$lib/ui/ChipPill.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import Segmented from "$lib/ui/Segmented.svelte";
  import TextButton from "$lib/ui/TextButton.svelte";

  const RANGES: { value: ReportRange; label: string }[] = [
    { value: "today", label: "오늘" },
    { value: "week", label: "이번 주" },
    { value: "last", label: "지난 주" },
    { value: "year", label: "올해" },
    { value: "custom", label: "기간" },
  ];
  const GROUPS: { value: ReportGroup; label: string }[] = [
    { value: "status", label: "상태별" },
    { value: "chip", label: "태그별" },
  ];

  let range = $state<ReportRange>("today");
  let group = $state<ReportGroup>("status");
  let markdown = $state(false);
  // 「기간」을 골랐을 때의 날짜. 처음에는 이번 주 첫날부터 오늘까지다.
  let from = $state(weekStart(clock.today, prefs.weekFirst));
  let to = $state(clock.today);
  /** 사용자가 고친 글. null 이면 만든 글을 그대로 보여 준다. */
  let draft = $state<string | null>(null);

  const report = $derived(
    buildReport(
      data.tasks,
      (id) => data.chipById.get(id)?.name ?? "",
      // 날짜 칸을 비우면 빈 글자가 오므로, 그때는 오늘로 본다.
      { range, from: from || clock.today, to: to || clock.today, group, markdown },
      clock.today,
      prefs.weekFirst,
      data.isOffDay,
    ),
  );

  /** 화면의 글. 사용자가 고쳤으면 고친 글이다. */
  const text = $derived(draft ?? report.text);

  /** 보기 조건을 바꾼다. 조건이 바뀌면 글을 새로 만들어야 하므로 고친 글은 버린다. */
  function reset(change: () => void) {
    change();
    draft = null;
  }
  const fileName = $derived(`업무보고_${yymmdd(clock.today)}.${markdown ? "md" : "txt"}`);
</script>

<section class="view">
  <header class="head">
    <h2>업무 보고</h2>
    <Segmented options={RANGES} value={range} onchange={(v) => reset(() => (range = v))} />
    {#if range === "custom"}
      <div class="dates">
        <input type="date" aria-label="시작일" value={from} onchange={(e) => reset(() => (from = e.currentTarget.value))} />
        <span>~</span>
        <input type="date" aria-label="마지막 날" value={to} onchange={(e) => reset(() => (to = e.currentTarget.value))} />
      </div>
    {/if}
    <Segmented options={GROUPS} value={group} onchange={(v) => reset(() => (group = v))} />
    <span class="spacer"></span>
    {#if draft !== null}<TextButton title="고친 내용을 버리고 지금 데이터로 다시 만든다" onclick={() => (draft = null)}>다시 만들기</TextButton>{/if}
    <IconButton icon="hash" title="마크다운 형식" active={markdown} onclick={() => reset(() => (markdown = !markdown))} />
    <IconButton icon="download" title="파일로 저장" onclick={() => actions.saveText(fileName, text)} />
    <Button icon="copy" primary onclick={() => actions.copyText(text)}>복사</Button>
  </header>

  <div class="body">
    <div class="counts">
      <ChipPill hue={155}>완료 {report.counts.done}</ChipPill>
      <ChipPill hue={250}>진행 {report.counts.doing}</ChipPill>
      <ChipPill hue={75}>멈춤 {report.counts.hold}</ChipPill>
    </div>
    <textarea value={text} oninput={(e) => (draft = e.currentTarget.value)} spellcheck="false" aria-label="보고 내용"></textarea>
  </div>
</section>

<style>
  .view {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }
  .head {
    flex: none;
    display: flex;
    align-items: center;
    gap: 10px;
    height: 88px;
    padding: 0 24px 0 32px;
  }
  h2 {
    margin: 0 14px 0 0;
    font-size: 24px;
    font-weight: 700;
    white-space: nowrap;
  }
  .spacer {
    margin-left: auto;
  }
  .dates {
    display: flex;
    align-items: center;
    gap: 2px;
    color: var(--tx-3);
  }
  .dates input {
    height: 34px;
    padding: 0 8px;
    border: 0;
    border-radius: 10px;
    outline: 0;
    background: none;
    font-size: 14px;
    color: var(--tx);
  }
  .dates input:hover,
  .dates input:focus {
    background: var(--fill);
  }
  .body {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    padding: 0 32px 30px;
  }
  .counts {
    display: flex;
    gap: 8px;
    margin-bottom: 16px;
  }
  textarea {
    flex: 1;
    min-height: 0;
    padding: 30px 36px;
    border: 0;
    border-radius: var(--r-lg);
    outline: 0;
    background: var(--fill);
    font-size: 15px;
    line-height: 1.95;
    resize: none;
  }
</style>
