// 운영체제별로 다른 키 · 이름. Mac 의 웹뷰(WKWebView)는 userAgent 에 "Macintosh" 를 적는다.

export const isMac = typeof navigator !== "undefined" && navigator.userAgent.includes("Mac");

/** 앱 안 단축키의 주 보조 키 이름: Mac 은 Cmd, Windows 는 Ctrl */
export const MOD = isMac ? "Cmd" : "Ctrl";

/** 주 보조 키(Mac Cmd · Windows Ctrl) 하나만 누른 상태인지 */
export const primaryOnly = (e: KeyboardEvent): boolean =>
  (isMac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey) && !e.altKey && !e.shiftKey;
