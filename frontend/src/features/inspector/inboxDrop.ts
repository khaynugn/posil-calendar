import { Kind } from "$lib/api";
import { actions } from "$lib/state/actions";
import { drag } from "$lib/state/drag.svelte";

/** 지금 끌고 있는 것을 날짜 미정으로 보낼 수 있는지: 날짜가 있는 업무만 된다 (일정에는 날짜가 꼭 있어야 한다). */
export const canDropToInbox = (): boolean => {
  const task = drag.moving?.task;
  return task !== undefined && task.kind === Kind.KindTask && task.start !== "";
};

/**
 * 끌어 온 업무를 놓으면 날짜 미정으로 보내는 자리로 만든다.
 * 쓰는 쪽: <div use:inboxDrop>
 */
export function inboxDrop(node: HTMLElement) {
  const over = (e: DragEvent) => {
    if (!canDropToInbox()) return;
    e.preventDefault(); // 여기에 놓을 수 있다고 브라우저에 알린다
    drag.hover(null, true);
  };
  const leave = (e: DragEvent) => {
    if (!(e.relatedTarget instanceof Node) || !node.contains(e.relatedTarget)) drag.hover(null);
  };
  const drop = (e: DragEvent) => {
    const task = drag.moving?.task;
    if (!task || !canDropToInbox()) return;
    e.preventDefault();
    drag.endMove();
    actions.setRange(task.id, { start: "", due: "" });
  };
  node.addEventListener("dragover", over);
  node.addEventListener("dragleave", leave);
  node.addEventListener("drop", drop);
  return {
    destroy() {
      node.removeEventListener("dragover", over);
      node.removeEventListener("dragleave", leave);
      node.removeEventListener("drop", drop);
    },
  };
}
