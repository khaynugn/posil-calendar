// 전역 단축키 표기. Go 쪽(Wails)이 읽는 모양은 "Alt+`" · "Ctrl+Alt+Space" 처럼 '+' 로 이은 글자다.
// Wails 는 Mac 에서 Alt 를 Option 으로, Super 를 Cmd 로 읽는다.
import { isMac } from "./platform";

/** 키보드 이벤트에서 단축키를 읽는 데 필요한 값 (KeyboardEvent 가 그대로 들어온다). */
export interface KeyCombo {
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
  metaKey: boolean;
  /** 눌린 자리의 이름. 한글 입력 중에도 같은 값이 온다 (예: "KeyK", "Space") */
  code: string;
}

export type HotkeyResult =
  | { ok: true; hotkey: string }
  /**
   * modifier-only: 아직 Ctrl 같은 키만 누른 중
   * need-modifier: Ctrl · Alt · Win 없이 누름
   * too-common: 다른 프로그램이 흔히 쓰는 조합 (Ctrl+C, Alt+F4 등)
   * unsupported: 쓸 수 없는 키
   */
  | { ok: false; reason: "modifier-only" | "need-modifier" | "too-common" | "unsupported" };

const MODIFIER_CODES = /^(Control|Alt|Shift|Meta)(Left|Right)$/;

/** 쓸 수 있는 키: 글자, 숫자, F1~F12, Space, `(숫자 1 왼쪽) */
function keyName(code: string): string | undefined {
  if (code === "Backquote") return "`";
  const letter = /^Key([A-Z])$/.exec(code)?.[1];
  if (letter) return letter;
  const digit = /^Digit(\d)$/.exec(code)?.[1];
  if (digit) return digit;
  if (/^F([1-9]|1[0-2])$/.test(code)) return code;
  return code === "Space" ? "Space" : undefined;
}

/**
 * 눌린 키 조합을 단축키 표기로 바꾼다.
 * 전역 단축키로 잡힌 조합은 다른 프로그램에서 먹지 않게 된다. 그래서 흔히 쓰는 조합은 받지 않는다.
 *   - Ctrl · Alt · Win 중 하나는 꼭 들어가야 한다.
 *   - 글자 · 숫자 · Space 는 보조 키(Ctrl · Alt · Shift · Win) 두 개와 함께여야 한다 (Ctrl+C, Alt+1 같은 조합을 막는다).
 *   - F1~F12 와 ` 는 보조 키 하나면 되지만 Alt+F4(창 닫기)와 Ctrl+`(VS Code 터미널)는 안 된다.
 *     Mac 의 Cmd+`(같은 앱의 창 바꾸기)도 안 된다.
 */
export function hotkeyFromEvent(e: KeyCombo, mac = isMac): HotkeyResult {
  if (MODIFIER_CODES.test(e.code)) return { ok: false, reason: "modifier-only" };
  if (!e.ctrlKey && !e.altKey && !e.metaKey) return { ok: false, reason: "need-modifier" };
  const key = keyName(e.code);
  if (!key) return { ok: false, reason: "unsupported" };
  const modifiers = [e.ctrlKey, e.altKey, e.shiftKey, e.metaKey].filter(Boolean).length;
  const oneModifierOk = key === "`" || (key.length > 1 && key !== "Space"); // F1~F12 와 `
  const taken = modifiers === 1 && ((key === "F4" && e.altKey) || (key === "`" && (e.ctrlKey || (mac && e.metaKey))));
  if ((!oneModifierOk && modifiers < 2) || taken) return { ok: false, reason: "too-common" };
  const parts = [e.ctrlKey && "Ctrl", e.altKey && "Alt", e.shiftKey && "Shift", e.metaKey && "Super", key].filter((p) => p !== false);
  return { ok: true, hotkey: parts.join("+") };
}

const MAC_KEY_NAMES: Record<string, string> = { Super: "Cmd", Alt: "Option", Ctrl: "Control" };

/** 화면에 키 하나씩 보여 주기 위해 나눈다. Windows 키는 "Win" 으로, Mac 은 Cmd · Option · Control 로 적는다. */
export const hotkeyKeys = (hotkey: string, mac = isMac): string[] =>
  hotkey.split("+").map((key) => (mac ? (MAC_KEY_NAMES[key] ?? key) : key === "Super" ? "Win" : key));
