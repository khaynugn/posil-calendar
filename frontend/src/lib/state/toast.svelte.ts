import { errorText } from "$lib/api";

const SHOW_MS = 2400;

/** 화면 아래에 잠깐 뜨는 알림 */
class ToastState {
  message = $state("");
  isError = $state(false);
  #timer: ReturnType<typeof setTimeout> | undefined;

  show(message: string, isError = false) {
    this.message = message;
    this.isError = isError;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => (this.message = ""), isError ? SHOW_MS * 2 : SHOW_MS);
  }

  /** 떠 있는 알림을 바로 걷는다. */
  hide() {
    clearTimeout(this.#timer);
    this.message = "";
  }

  /** 오류는 삼키지 않고 반드시 사용자에게 보여 준다. */
  error(e: unknown) {
    console.error(e);
    this.show(errorText(e), true);
  }
}

export const toast = new ToastState();
