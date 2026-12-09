/**
 * 팝업 · 메뉴가 열려 있을 때의 Esc 는 그것만 닫고, 창의 다른 Esc 처리(상세 닫기 등)로 넘기지 않는다.
 * `<svelte:window onkeydowncapture={...}>` 에 건다. 붙잡는 단계(capture)라 다른 처리보다 먼저 받는다.
 */
export const escapeCloses =
  (isOpen: () => boolean, close: () => void) =>
  (e: KeyboardEvent): void => {
    if (!isOpen() || e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    close();
  };
