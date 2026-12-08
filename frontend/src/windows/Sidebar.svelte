<!--
  왼쪽 메뉴: 화면 고르기, 칩 목록(만들기 · 걸러 보기 · 색 바꾸기 · 지우기), 마지막 백업 시각.
  좁히면(ui.sideCompact) 아이콘 줄이 된다. 이름 · 개수는 말풍선(data-tip)으로 보이고, 칩은 색 점만 남아 걸러 보기만 된다.
  칩 만들기 · 색 바꾸기 · 지우기는 펼쳤을 때만 한다.
-->
<script lang="ts">
  import { Kind, Status, type Chip } from "$lib/api";
  import { dayAndTime, diffDays, fmt } from "$lib/core/dates";
  import { CHIP_HUES } from "$lib/core/palette";
  import { actions } from "$lib/state/actions";
  import { clock } from "$lib/state/clock.svelte";
  import { data } from "$lib/state/data.svelte";
  import { deleteAsk } from "$lib/state/deleteAsk.svelte";
  import { prefs } from "$lib/state/prefs.svelte";
  import { ui, type Screen } from "$lib/state/ui.svelte";
  import Icon from "$lib/ui/Icon.svelte";
  import IconButton from "$lib/ui/IconButton.svelte";
  import type { IconName } from "$lib/ui/icons";

  const SCREENS: { screen: Screen; label: string; icon: IconName; hue: number }[] = [
    { screen: "calendar", label: "달력", icon: "calendar", hue: 250 },
    { screen: "report", label: "업무 보고", icon: "report", hue: 295 },
    { screen: "settings", label: "백업 · 설정", icon: "database", hue: 160 },
  ];

  let formOpen = $state(false);
  let name = $state("");
  let hue = $state<number>(CHIP_HUES[0]);
  /** 색 줄을 펼친 칩. 칩 앞의 색 점을 누르면 펼쳐지고, 색을 고르거나 점을 다시 누르면 닫힌다. */
  let recoloring = $state<number | null>(null);

  // 분류 걸러 보기. 업무는 끝나지 않은 수, 일정은 오늘부터 앞으로 남은 수를 적는다
  const KINDS: { kind: Kind; label: string; icon: IconName }[] = [
    { kind: Kind.KindTask, label: "업무", icon: "task" },
    { kind: Kind.KindEvent, label: "일정", icon: "event" },
  ];
  const kindCount = $derived.by(() => {
    let tasks = 0;
    let events = 0;
    for (const t of data.tasks) {
      if (t.kind === Kind.KindEvent) events += t.due >= clock.today ? 1 : 0;
      else tasks += t.status === Status.StatusDone ? 0 : 1;
    }
    return { [Kind.KindTask]: tasks, [Kind.KindEvent]: events } as Record<string, number>;
  });

  // 칩마다 아직 끝나지 않은 업무 수 (일정은 끝내는 것이 아니라서 세지 않는다)
  const openCount = $derived.by(() => {
    const counts = new Map<number, number>();
    for (const task of data.tasks) {
      if (task.status === Status.StatusDone || task.kind === Kind.KindEvent) continue;
      for (const id of task.chipIds) counts.set(id, (counts.get(id) ?? 0) + 1);
    }
    return counts;
  });
  const lastBackup = $derived(dayAndTime(prefs.backup.lastAt, clock.today));
  /** 백업한 지 이만큼 지나면 경고로 보여 준다 (자동 백업은 하루 한 번) */
  const STALE_DAYS = 7;
  const backupAge = $derived(lastBackup ? diffDays(fmt(new Date(prefs.backup.lastAt)), clock.today) : Infinity);
  const backupStale = $derived(backupAge > STALE_DAYS);
  const backupTitle = $derived(!lastBackup ? "아직 백업하지 않았습니다" : backupStale ? `백업한 지 ${backupAge}일 지났습니다` : "마지막 백업");

  /** 분류를 누르면 그 분류만 본다. 칩과 같이 걸면 둘 다 맞는 것만 남는다. */
  function filterByKind(kind: string) {
    ui.toggleKind(kind);
    ui.screen = "calendar";
  }

  /** 끝낸 업무 빼고 보기. 걸러 보기는 달력 화면에 있으므로 달력으로 간다. */
  function toggleHideDone() {
    ui.hideDone = !ui.hideDone;
    ui.screen = "calendar";
  }

  /** 칩을 누르면 걸러 보기에 넣거나 뺀다. 여러 칩을 고르면 그중 하나라도 붙은 것을 본다. 걸러 보기는 달력 화면에 있으므로 달력으로 간다. */
  function filterBy(chipId: number) {
    ui.toggleChip(chipId);
    ui.screen = "calendar";
  }

  /** 좁혔을 때 말풍선에 이름과 개수를 함께 적는다 */
  const withCount = (label: string, count: number | undefined) => (count ? `${label} ${count}` : label);

  /**
   * 좁혔을 때의 말풍선. 브라우저 기본 말풍선(title)은 1초 가까이 기다렸다 떠서, data-tip 이 붙은 항목에 직접 그린다.
   * 처음 뜰 때만 잠깐(CSS animation-delay) 기다리고, 떠 있는 동안 다른 항목으로 옮기면 바로 따라간다.
   */
  let tip = $state<{ text: string; x: number; y: number } | null>(null);
  /** 말풍선 높이(px, 아래 .tip). 항목 가운데에 놓되 0.5px 에 걸리면 글자가 흐려져서 위치를 정수로 맞춘다 */
  const TIP_H = 27;

  function showTip(e: PointerEvent) {
    const el = e.target instanceof Element ? e.target.closest<HTMLElement>("[data-tip]") : null;
    if (!el?.dataset.tip) return void (tip = null);
    const r = el.getBoundingClientRect();
    tip = { text: el.dataset.tip, x: Math.round(r.right + 8), y: Math.round(r.top + (r.height - TIP_H) / 2) };
  }

  function toggleForm() {
    formOpen = !formOpen;
    name = "";
  }

  async function onkeydown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      e.preventDefault(); // 창의 다른 Esc 처리(날짜 선택 풀기 등)로 넘어가지 않게 한다
      formOpen = false;
      return;
    }
    if (e.key !== "Enter" || e.isComposing || !name.trim()) return;
    if (await actions.createChip(name.trim(), hue)) formOpen = false;
  }

  async function recolor(chip: Chip, h: number) {
    if (await actions.setChipHue(chip, h)) recoloring = null;
  }

  /** 폼이 열리면 이름 칸에 바로 쓸 수 있게 한다. */
  function focusOnOpen(node: HTMLInputElement) {
    node.focus();
  }
</script>

<nav class="side" class:compact={ui.sideCompact} onpointerover={showTip} onpointerleave={() => (tip = null)} onscroll={() => (tip = null)}>
  <!-- 메뉴 머리: 좁히기 · 펴기 버튼. 한 자리에서 눌러 좁히고 펼 수 있게 두 상태에서 같은 자리에 둔다 -->
  <div class="side-head">
    <IconButton icon="panelLeft" title={ui.sideCompact ? "왼쪽 메뉴 펴기 (Ctrl+B)" : "왼쪽 메뉴 좁히기 (Ctrl+B)"} size={30} iconSize={16} onCanvas onclick={() => ui.toggleSide()} />
  </div>
  {#each SCREENS as item (item.screen)}
    <button
      type="button"
      class="item"
      class:current={ui.screen === item.screen}
      aria-current={ui.screen === item.screen}
      data-tip={ui.sideCompact ? item.label : undefined}
      aria-label={item.label}
      onclick={() => (ui.screen = item.screen)}
    >
      <span class="tile hue-soft" style:--h={item.hue}><Icon name={item.icon} size={16} /></span><span class="name">{item.label}</span>
    </button>
  {/each}

  <div class="label">분류</div>
  {#each KINDS as k (k.kind)}
    <button type="button" class="item" class:current={ui.kind === k.kind} title={ui.sideCompact ? undefined : "이 분류만 보기"} data-tip={ui.sideCompact ? withCount(k.label, kindCount[k.kind]) : undefined} aria-label={k.label} aria-pressed={ui.kind === k.kind} onclick={() => filterByKind(k.kind)}>
      <span class="kind-icon"><Icon name={k.icon} size={16} /></span>
      <span class="name">{k.label}</span>
      <span class="count">{kindCount[k.kind] || ""}</span>
    </button>
  {/each}
  <!-- 끝낸 업무를 빼고 보기. 분류 · 칩 걸러 보기와 함께 걸린다. 수는 끝내지 않은 업무 수다 -->
  <button type="button" class="item" class:current={ui.hideDone} title={ui.sideCompact ? undefined : "끝낸 업무 빼고 보기"} data-tip={ui.sideCompact ? withCount("미완료", kindCount[Kind.KindTask]) : undefined} aria-label="미완료" aria-pressed={ui.hideDone} onclick={toggleHideDone}>
    <span class="kind-icon"><Icon name="circleDashed" size={16} /></span>
    <span class="name">미완료</span>
    <span class="count">{kindCount[Kind.KindTask] || ""}</span>
  </button>

  <div class="label">
    칩
    <!-- 좁혔을 때 묶음 이름 자리는 가는 선만 남는다 -->
    <IconButton icon={formOpen ? "x" : "plus"} title={formOpen ? "닫기" : "칩 만들기"} size={30} iconSize={15} onCanvas onclick={toggleForm} />
  </div>

  <!-- 색 고르기 줄. 칩 만들기와 칩 색 바꾸기가 같이 쓴다 -->
  {#snippet swatches(current: number, onpick: (h: number) => void)}
    <div class="swatches">
      {#each CHIP_HUES as h (h)}
        <button type="button" class="hue-dot" class:picked={current === h} style:--h={h} title="색 선택" aria-label="색 선택" aria-pressed={current === h} onclick={() => onpick(h)}></button>
      {/each}
    </div>
  {/snippet}

  {#each data.chips as chip (chip.id)}
    {@const on = ui.chipIds.includes(chip.id)}
    <div class="chip-row" class:current={on}>
      <button
        type="button"
        class="item"
        title={ui.sideCompact ? undefined : on ? "이 칩 빼기" : "이 칩도 보기 (여러 개 고를 수 있음)"}
        data-tip={ui.sideCompact ? withCount(chip.name, openCount.get(chip.id)) : undefined}
        aria-label={chip.name}
        aria-pressed={on}
        onclick={() => filterBy(chip.id)}
      >
        <!-- 색 점 자리. 점은 그 위에 따로 놓인 「색 바꾸기」 버튼이 그린다 (버튼 안에 버튼을 넣을 수 없어서). 좁혔을 때는 색 바꾸기가 없으므로 여기에 점을 그린다 -->
        <i class="dot-space" class:hue-dot={ui.sideCompact} style:--h={chip.hue}></i>
        <span class="name">{chip.name}</span>
        <span class="count">{openCount.get(chip.id) ?? ""}</span>
      </button>
      {#if !ui.sideCompact}
      <button
        type="button"
        class="recolor"
        title="색 바꾸기"
        aria-label="색 바꾸기"
        aria-expanded={recoloring === chip.id}
        onclick={() => (recoloring = recoloring === chip.id ? null : chip.id)}
      >
        <i class="dot hue-dot" class:open={recoloring === chip.id} style:--h={chip.hue}></i>
      </button>
      <span class="remove"><IconButton icon="x" title="칩 지우기" size={26} iconSize={13} onclick={() => deleteAsk.chip(chip)} /></span>
      {/if}
    </div>
    {#if recoloring === chip.id && !ui.sideCompact}
      <div class="recolor-row">{@render swatches(chip.hue, (h) => recolor(chip, h))}</div>
    {/if}
  {/each}

  {#if formOpen && !ui.sideCompact}
    <div class="form">
      <input use:focusOnOpen bind:value={name} {onkeydown} placeholder="칩 이름" autocomplete="off" spellcheck="false" />
      {@render swatches(hue, (h) => (hue = h))}
    </div>
  {/if}

  <!-- 마지막으로 백업한 때. 누르면 백업 · 설정 화면으로 간다 -->
  <!-- 백업이 없거나 오래됐으면 초록 체크 대신 주황 느낌표로 알린다 -->
  <button
    type="button"
    class="backup"
    class:stale={backupStale}
    title={ui.sideCompact ? undefined : backupTitle}
    data-tip={ui.sideCompact ? `${lastBackup ? `백업 ${lastBackup}` : "백업 없음"}${lastBackup && backupStale ? ` (${backupAge}일 지남)` : ""}` : undefined}
    onclick={() => (ui.screen = "settings")}
  >
    <Icon name={backupStale ? "important" : "checkCircle"} size={15} /><span class="name">{lastBackup ? `백업 ${lastBackup}` : "백업 없음"}</span>
  </button>
</nav>
{#if tip && ui.sideCompact}
  <div class="tip" aria-hidden="true" style:left="{tip.x}px" style:top="{tip.y}px">{tip.text}</div>
{/if}

<style>
  .side {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-height: 0;
    padding: 6px 14px 0;
    overflow: hidden auto;
    transition: padding 0.24s cubic-bezier(0.2, 0, 0, 1);
  }

  /* 좁히기 버튼은 펼쳤을 때와 좁혔을 때 같은 자리(창 왼쪽에서 13px)에 둔다. 좁힌 아이콘 줄의 가운데(28px)와 맞는 자리다 */
  .side-head {
    flex: none;
    display: flex;
    margin-left: -1px;
    padding: 0 0 4px;
    transition: padding 0.24s cubic-bezier(0.2, 0, 0, 1);
  }
  .compact .side-head {
    padding-left: 7px;
  }

  /* 좁힌 아이콘 줄(56px): 버튼은 42px 정사각형이 되고 아이콘(26px)이 가운데 온다 */
  .compact {
    padding: 6px 7px 0;
  }
  .compact .item {
    padding: 0 8px;
  }
  .compact .name,
  .compact .count {
    display: none;
  }
  .compact .label {
    height: 1px;
    margin: 14px 8px 6px;
    background: var(--line);
    font-size: 0;
  }
  .compact .label > :global(*) {
    display: none;
  }
  /* 켜진 칩은 흰 바탕에 더해 점 둘레에 같은 색 고리를 두른다 (펼쳤을 때 색 바꾸는 중의 점과 같은 모양) */
  .compact .current .dot-space {
    outline: 2px solid oklch(0.76 0.13 var(--h));
    outline-offset: 2px;
  }
  .compact .backup {
    justify-content: center;
    padding: 14px 0 8px;
  }
  .item {
    flex: none;
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    height: 42px;
    padding: 0 12px 0 9px;
    border-radius: var(--r-md);
    color: #3d4350;
    font-size: 14.5px;
    text-align: left;
  }
  .item:hover {
    background: rgb(255 255 255 / 0.5);
  }
  .current.item,
  .current > .item {
    background: var(--surface);
    color: var(--tx);
    font-weight: 600;
    box-shadow:
      0 0 0 1px rgb(0 0 0 / 0.04),
      0 2px 6px rgb(40 40 90 / 0.06);
  }
  .tile {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: var(--r-sm);
  }
  .label {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin: 22px 0 4px 12px;
    font-size: 12.5px;
    color: var(--tx-2);
  }
  /* 분류 아이콘 자리: 칩의 색 점 자리(26px)와 폭을 맞춰 이름이 같은 선에서 시작한다 */
  .kind-icon {
    flex: none;
    display: grid;
    place-items: center;
    width: 26px;
    color: var(--tx-2);
  }
  .current .kind-icon {
    color: var(--ac);
  }
  .dot,
  .dot-space {
    flex: none;
    width: 10px;
    height: 10px;
    margin: 0 8px;
    border-radius: 50%;
  }
  /* 칩 앞의 색 점 = 색 바꾸기 버튼. 줄의 점 자리 위에 겹쳐 놓는다 */
  .recolor {
    position: absolute;
    top: 8px;
    left: 4px;
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: 8px;
  }
  .recolor .dot {
    margin: 0;
    transition: transform 0.15s;
  }
  .recolor:hover .dot,
  .recolor .dot.open {
    transform: scale(1.3);
  }
  .recolor .dot.open {
    outline: 2px solid oklch(0.76 0.13 var(--h));
    outline-offset: 2px;
  }
  .recolor-row {
    flex: none;
    padding: 0 0 8px 5px;
  }
  .recolor-row .swatches {
    margin-top: 6px;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .count {
    font-size: 12.5px;
    font-weight: 400;
    color: var(--tx-2);
  }

  /* 칩 한 줄: 마우스를 올리면 업무 수 자리에 지우기 버튼이 나타난다 */
  .chip-row {
    position: relative;
    flex: none;
  }
  .remove {
    position: absolute;
    top: 8px;
    right: 6px;
    opacity: 0;
  }
  .chip-row:hover .remove,
  .remove:focus-within {
    opacity: 1;
  }
  .chip-row:hover .count,
  .chip-row:focus-within .count {
    visibility: hidden;
  }

  /* 칩 만들기: 이름을 적고 색을 고른 뒤 Enter */
  .form {
    flex: none;
    padding: 8px 2px 4px;
  }
  .form input {
    width: 100%;
    height: 36px;
    padding: 0 12px;
    border: 0;
    border-radius: 10px;
    outline: 0;
    background: var(--surface);
    box-shadow: 0 0 0 1px rgb(0 0 0 / 0.07);
    font-size: 14px;
  }
  /* 8색이 왼쪽 칸 너비(약 180px)에 다 들어가게 간격은 남는 폭을 나눠 쓴다. 점은 줄어들지 않게 고정한다 (줄면 타원이 된다) */
  .swatches {
    display: flex;
    justify-content: space-between;
    margin: 12px 8px 0;
  }
  .swatches button {
    flex: none;
    width: 16px;
    height: 16px;
    border-radius: 50%;
  }
  /* 고른 색은 같은 색 고리를 한 겹 두른다 (안쪽 흰 띠로 띄운다) */
  .swatches .picked {
    outline: 2px solid oklch(0.76 0.13 var(--h));
    outline-offset: 2px;
  }

  /* 좁힌 메뉴의 말풍선. 메뉴는 넘친 것을 자르므로(overflow) 메뉴 밖에 화면 기준으로 띄운다 */
  .tip {
    position: fixed;
    z-index: 50;
    /* 아래를 1px 덜 띄워 높이를 27px(홀수)로 둔다. 글자 잉크(11px) 위아래가 8px 씩 같아진다 */
    padding: 5px 9px 4px;
    border-radius: 6px;
    background: var(--tx);
    color: #fff;
    font-size: 12.5px;
    line-height: 18px;
    white-space: nowrap;
    pointer-events: none;
    animation: tip-in 0.1s 0.15s both;
  }
  @keyframes tip-in {
    from {
      opacity: 0;
    }
  }

  .backup {
    flex: none;
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: auto;
    padding: 14px 12px 8px;
    font-size: 12.5px;
    color: var(--tx-2);
    text-align: left;
  }
  .backup :global(svg) {
    color: var(--green);
  }
  .backup.stale :global(svg) {
    color: var(--amber);
  }
  .backup:hover {
    color: var(--tx);
  }
</style>
