import { addDays, diffDays, fmt, toDate, weekStart, weekday, WEEKDAYS, type ISODate, type WeekFirst } from "./dates";

/** 글에서 값으로 읽은 말의 종류: 날짜(기간 포함) · 우선순위 · 칩 */
export type QuickKind = "date" | "prio" | "chip";

/** 값으로 읽은 말 하나가 입력한 글의 어디에 있는지 (from 부터 to 앞까지) */
export interface QuickToken {
  from: number;
  to: number;
  kind: QuickKind;
}

/** 한 줄 입력을 풀어낸 결과. 날짜가 없으면 start · due 가 빈 글자다. */
export interface QuickParse {
  title: string;
  start: ISODate | "";
  due: ISODate | "";
  /** 1 높음, 2 보통, 3 낮음. 글에 적지 않았으면 2 다 (적었는지는 tokens 에 prio 가 있는지로 안다) */
  prio: 1 | 2 | 3;
  /** '#' 로 적은 칩 이름들 */
  chips: string[];
  /** 값으로 읽은 말들. 글에 나온 순서다 */
  tokens: QuickToken[];
}

const PRIO = { 높음: 1, 보통: 2, 낮음: 3 } as const;
const RELATIVE_DAYS = ["오늘", "내일", "모레"];

// 앞뒤가 공백일 때만 읽는다. 읽은 말은 빈칸으로 바뀌므로 나란히 적은 말도 차례로 읽힌다.
const CHIP_PATTERN = /(?<=\s)#([^\s#!]+)/g;
const PRIO_PATTERN = /(?<=\s)!(높음|보통|낮음)?(?=\s)/g;
// 날짜 표현: 오늘 · 내일 · 모레, (다음주) X요일, M/D, M월 D일. 뒤에 '부터' · '까지' 가 붙을 수 있다.
// 앞뒤가 공백이나 '~' 일 때만 날짜로 본다 ("오늘의집" 같은 낱말을 날짜로 오해하지 않기 위해).
const DATE_PATTERN =
  /(?<=[\s~])(오늘|내일|모레|(다음\s?주\s?)?([월화수목금토일])요일|(\d{1,2})\/(\d{1,2})|(\d{1,2})월\s?(\d{1,2})일)\s?(?:부터|까지)?(?=[\s~])/g;
const SPAN_PATTERN = /(\d{1,2})일\s?(?:간|동안)/g;

/**
 * 한 줄 입력을 제목 · 기간 · 우선순위 · 칩으로 나눈다. 시각은 읽지 않는다 ("3시 방향 점검" 같은 제목 때문에 버튼으로만 고른다).
 * 예: "금요일까지 견적 비교 !높음 #구매", "12/8~12/10 VM 테스트", "내일 3일간 가이드 보완"
 */
export function parseQuick(text: string, today: ISODate, weekFirst: WeekFirst): QuickParse {
  const out: QuickParse = { title: "", start: "", due: "", prio: 2, chips: [], tokens: [] };
  const dates: ISODate[] = [];
  const year = toDate(today).getFullYear();
  let span = 0;
  let rest = ` ${text} `;

  // 읽은 말은 같은 길이의 빈칸으로 바꾼다. 남은 글의 자리가 입력한 글의 자리와 같아야 읽은 말의 자리(tokens)를 적을 수 있다.
  const take = (pattern: RegExp, kind: QuickKind, found: (m: RegExpExecArray) => void) => {
    for (const m of [...rest.matchAll(pattern)]) {
      found(m);
      // 앞에 붙인 빈칸 한 칸만큼 당긴다. 날짜 표현 끝에 딸려 온 빈칸은 뺀다.
      out.tokens.push({ from: m.index - 1, to: m.index - 1 + m[0].trimEnd().length, kind });
      rest = rest.slice(0, m.index) + " ".repeat(m[0].length) + rest.slice(m.index + m[0].length);
    }
  };

  take(CHIP_PATTERN, "chip", (m) => {
    if (!out.chips.includes(m[1]!)) out.chips.push(m[1]!);
  });
  take(PRIO_PATTERN, "prio", (m) => {
    out.prio = PRIO[(m[1] as keyof typeof PRIO | undefined) ?? "높음"];
  });
  take(DATE_PATTERN, "date", (m) => {
    dates.push(resolveDate({ word: m[1]!, next: !!m[2], wd: m[3], month: m[4] ?? m[6], day: m[5] ?? m[7] }, today, year, weekFirst));
  });
  take(SPAN_PATTERN, "date", (m) => {
    span ||= Number(m[1]);
  });

  const first = dates.sort()[0];
  if (first) {
    out.start = first;
    out.due = dates.length > 1 ? dates[dates.length - 1]! : addDays(first, Math.max(0, span - 1));
  } else if (span) {
    out.start = today;
    out.due = addDays(today, span - 1);
  }
  out.tokens.sort((a, b) => a.from - b.from);
  out.title = tidy(rest);
  return out;
}

/** 날짜 사이에 혼자 남은 '~' 를 빼고 빈칸을 하나로 줄인다. */
const tidy = (s: string) => s.replace(/\s~(?=\s)/g, " ").replace(/\s+/g, " ").trim();

/**
 * 글에서 kind 종류의 말만 지운다 (버튼으로 같은 값을 고르면 글에 적은 말은 필요 없다).
 * 그 종류의 말이 없으면 글을 건드리지 않는다.
 * 지운 자리 양옆이 이어져 같은 종류로 새로 읽히는 말("12월 내일 5일" 의 "12월 5일")이 생기면 그것도 지운다.
 */
export function stripQuick(text: string, kind: QuickKind, today: ISODate, weekFirst: WeekFirst): string {
  // 지울 때마다 글이 짧아지므로 반드시 끝난다.
  for (;;) {
    const cut = parseQuick(text, today, weekFirst).tokens.filter((t) => t.kind === kind);
    if (cut.length === 0) return text;
    let out = " ";
    let at = 0;
    for (const t of cut) {
      out += `${text.slice(at, t.from)} `;
      at = t.to;
    }
    text = tidy(`${out}${text.slice(at)} `);
  }
}

interface DateWords {
  word: string;
  next: boolean;
  wd?: string;
  month?: string;
  day?: string;
}

function resolveDate(w: DateWords, today: ISODate, year: number, weekFirst: WeekFirst): ISODate {
  if (w.wd) {
    const target = WEEKDAYS.indexOf(w.wd);
    // "다음주 수요일" 은 다음 주의 그 요일, 그냥 "수요일" 은 오늘을 포함해 가장 가까운 그 요일.
    return w.next
      ? addDays(weekStart(today, weekFirst), 7 + ((target - weekFirst + 7) % 7))
      : addDays(today, (target - weekday(today) + 7) % 7);
  }
  if (w.month && w.day) {
    const at = (y: number) => fmt(new Date(y, Number(w.month) - 1, Number(w.day)));
    // 반년 넘게 지난 날짜는 내년으로 본다 (12월에 "1/5" 라고 적는 경우).
    return diffDays(at(year), today) > 180 ? at(year + 1) : at(year);
  }
  return addDays(today, RELATIVE_DAYS.indexOf(w.word));
}
