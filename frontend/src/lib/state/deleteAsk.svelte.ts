import type { Chip, DeleteScope, Task } from "$lib/api";
import { actions } from "./actions";

/** 삭제 확인 팝업의 단추 하나: 누르면 팝업을 닫고 run 을 부른다 */
export interface DeleteChoice {
  label: string;
  run: () => void;
}

/** 떠 있는 삭제 확인 팝업의 내용 (lib/ui/DeleteDialog 가 그린다) */
export interface DeleteAsk {
  /** 지울 것의 이름 */
  name: string;
  hint: string;
  choices: DeleteChoice[];
}

const SCOPES: { scope: DeleteScope; label: string }[] = [
  { scope: "one", label: "이 날만" },
  { scope: "following", label: "이 날부터" },
  { scope: "all", label: "모든 반복" },
];

/**
 * 삭제 확인 팝업. 지우는 곳(상세 머리 줄 · 업무 메뉴 · 칩 목록 · Delete 키)은 여기에 묻고, 본 창(MainWindow)이 팝업을 띄운다.
 * 지울 대상은 물을 때 잡아 두므로, 팝업이 닫히며 상세가 바뀌어도 그 대상을 지운다.
 */
class DeleteAskState {
  current = $state<DeleteAsk | null>(null);

  task(task: Task) {
    this.current = task.seriesId
      ? {
          name: task.title,
          hint: "반복 일정입니다. 지울 범위를 고르세요. 되돌릴 수 없습니다.",
          choices: SCOPES.map((s) => ({ label: s.label, run: () => actions.remove(task, s.scope) })),
        }
      : {
          name: task.title,
          hint: "체크리스트와 메모도 함께 지워지며 되돌릴 수 없습니다.",
          choices: [{ label: "삭제", run: () => actions.remove(task) }],
        };
  }

  chip(chip: Chip) {
    this.current = {
      name: `「${chip.name}」 태그`,
      hint: "이 태그가 붙은 업무에서도 태그가 빠지며 되돌릴 수 없습니다. 업무는 지워지지 않습니다.",
      choices: [{ label: "삭제", run: () => actions.removeChip(chip) }],
    };
  }

  close() {
    this.current = null;
  }
}

export const deleteAsk = new DeleteAskState();
