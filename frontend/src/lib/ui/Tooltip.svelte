<!--
  앱 전체의 말풍선. 본 창(MainWindow)에 하나 둔다.
  빠른 입력 창은 창 높이가 입력 칸만 해서 말풍선이 창 밖으로 잘리므로 두지 않는다 (그 창은 창 밖에도 뜨는 기본 말풍선을 쓴다).
  브라우저 기본 말풍선(title)은 1초 가까이 기다렸다 뜨고 그 시간을 바꿀 수 없어서, title 이 붙은 요소에 마우스를 올리면 이것이 대신 그린다.
  그래서 말풍선이 필요한 곳은 평소처럼 title 만 적으면 된다.
  - 뜨기까지 기다리는 시간은 tokens.css 의 --tip-delay 하나로 정한다. 떠 있던 말풍선을 바로 옆으로 옮길 때는 기다리지 않는다.
  - 기본은 요소 아래에 뜬다. 조상에 data-tip-side="right" 가 있으면 오른쪽에 뜬다 (좁힌 왼쪽 메뉴).
  - 떠 있는 동안에는 기본 말풍선이 겹쳐 뜨지 않게 title 을 잠시 data-tip-title 로 옮겨 두고, 내려가면 되돌린다.
  - 누르면 내려가고, 그 요소에서 마우스가 나갈 때까지 다시 뜨지 않는다 (기본 말풍선과 같다).
-->
<script lang="ts">
  import { onMount } from "svelte";

  /** 요소와 말풍선 사이 · 창 가장자리와의 여백(px) */
  const GAP = 6;
  const EDGE = 4;
  /** 말풍선이 내려간 뒤 이 시간(ms) 안에 다른 요소에 올리면 기다리지 않고 바로 띄운다 (항목 사이 틈을 지날 때) */
  const WARM_MS = 300;

  let text = $state("");
  let anchor = $state<DOMRect | null>(null);
  let right = $state(false);
  let warm = $state(false);
  let box: HTMLDivElement | undefined = $state();
  let pos = $state({ x: 0, y: 0 });

  /** 지금 말풍선을 띄운 요소 (title 을 잠시 빼 둔 요소) */
  let target: HTMLElement | null = null;
  /** 눌러서 내린 요소. 마우스가 나갈 때까지 다시 띄우지 않는다 */
  let pressed: HTMLElement | null = null;
  let hiddenAt = 0;

  function restoreTitle() {
    if (!target) return;
    const saved = target.dataset.tipTitle;
    delete target.dataset.tipTitle;
    // 떠 있는 동안 화면이 title 을 새로 적었으면 그것을 둔다
    if (saved !== undefined && !target.hasAttribute("title")) target.setAttribute("title", saved);
    target = null;
  }

  function hide() {
    if (!anchor) return;
    restoreTitle();
    anchor = null;
    hiddenAt = performance.now();
  }

  function show(el: HTMLElement, title: string) {
    warm = anchor !== null || performance.now() - hiddenAt < WARM_MS;
    restoreTitle();
    target = el;
    el.dataset.tipTitle = title;
    el.removeAttribute("title");
    text = title;
    right = el.closest("[data-tip-side='right']") !== null;
    anchor = el.getBoundingClientRect();
  }

  function onover(e: PointerEvent) {
    // 띄운 요소는 title 을 data-tip-title 로 옮겨 두었으므로 둘 다 찾는다 (안쪽 아이콘 위로 옮겨도 같은 요소로 본다)
    const el = e.target instanceof Element ? e.target.closest<HTMLElement>("[title], [data-tip-title]") : null;
    if (el === target) return;
    if (el !== pressed) pressed = null;
    const title = el?.getAttribute("title");
    if (!el || !title || el === pressed) return hide();
    show(el, title);
  }

  function onpress() {
    pressed = target;
    hide();
  }

  // 위치는 그려진 말풍선의 크기를 재서 정한다. 0.5px 에 걸리면 글자가 흐려지므로 정수로 맞춘다
  $effect(() => {
    if (!anchor || !box) return;
    const w = box.offsetWidth;
    const h = box.offsetHeight;
    if (right) {
      pos = { x: Math.round(anchor.right + GAP), y: Math.round(anchor.top + (anchor.height - h) / 2) };
      return;
    }
    const x = Math.min(Math.max(EDGE, anchor.left + (anchor.width - w) / 2), innerWidth - w - EDGE);
    const below = anchor.bottom + GAP;
    pos = { x: Math.round(x), y: Math.round(below + h > innerHeight - EDGE ? anchor.top - GAP - h : below) };
  });

  onMount(() => {
    const opts = { capture: true, passive: true };
    const out = (e: PointerEvent) => e.relatedTarget === null && hide(); // 창 밖으로 나감
    document.addEventListener("pointerover", onover, opts);
    document.addEventListener("pointerout", out, opts);
    document.addEventListener("pointerdown", onpress, opts);
    document.addEventListener("keydown", hide, opts);
    document.addEventListener("scroll", hide, opts);
    window.addEventListener("blur", hide);
    return () => {
      hide();
      document.removeEventListener("pointerover", onover, opts);
      document.removeEventListener("pointerout", out, opts);
      document.removeEventListener("pointerdown", onpress, opts);
      document.removeEventListener("keydown", hide, opts);
      document.removeEventListener("scroll", hide, opts);
      window.removeEventListener("blur", hide);
    };
  });
</script>

{#if anchor}
  <div class="tip" class:warm aria-hidden="true" bind:this={box} style:left="{pos.x}px" style:top="{pos.y}px">{text}</div>
{/if}

<style>
  .tip {
    position: fixed;
    z-index: 1000;
    max-width: 320px;
    /* 아래를 1px 덜 띄워 한 줄 높이를 27px(홀수)로 둔다. 글자 잉크(11px) 위아래가 8px 씩 같아진다 */
    padding: 5px 9px 4px;
    border-radius: 6px;
    background: var(--tx);
    color: #fff;
    font-size: 12.5px;
    font-weight: 400;
    line-height: 18px;
    white-space: pre-line;
    overflow-wrap: anywhere;
    pointer-events: none;
    animation: tip-in 0.1s var(--tip-delay) both;
  }
  .warm {
    animation: none;
  }
  @keyframes tip-in {
    from {
      opacity: 0;
    }
  }
</style>
