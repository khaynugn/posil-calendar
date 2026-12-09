import { addDays, diffDays, fmt, toDate, weekStart, weekday, WEEKDAYS, type ISODate, type WeekFirst } from "./dates";

/** 날짜로 읽은 말 하나가 입력한 글의 어디에 있는지 (from 부터 to 앞까지) */
export interface QuickToken {
  from: number;
  to: number;
}

/** 한 줄 입력을 풀어낸 결과. 날짜가 없으면 start · due 가 빈 글자다. */
export interface QuickParse {
  title: string;
  start: ISODate | "";
  due: ISODate | "";
  /** 날짜로 읽은 말들. 글에 나온 순서다 */
  tokens: QuickToken[];
}

const RELATIVE_DAYS = ["오늘", "내일", "모레"];

// 날짜 표현: 오늘 · 내일 · 모레, (다음주) X요일, M/D, M월 D일. 뒤에 '부터' · '까지' 가 붙을 수 있다.
// 앞뒤가 공백이나 '~' 일 때만 날짜로 본다 ("오늘의집" 같은 낱말을 날짜로 오해하지 않기 위해).
const DATE_PATTERN =
  /(?<=[\s~])(오늘|내일|모레|(다음\s?주\s?)?([월화수목금토일])요일|(\d{1,2})\/(\d{1,2})|(\d{1,2})월\s?(\d{1,2})일)\s?(?:부터|까지)?(?=[\s~])/g;
const SPAN_PATTERN = /(\d{1,2})일\s?(?:간|동안)/g;

/**
 * 한 줄 입력을 제목과 기간으로 나눈다. 글에서 읽는 것은 날짜뿐이다.
 * 시각 · 우선순위 · 칩은 읽지 않는다 ("3시 방향 점검" 같은 제목을 잘못 읽지 않게 버튼으로만 고른다).
 * 예: "금요일까지 견적 비교", "12/8~12/10 VM 테스트", "내일 3일간 가이드 보완"
 */
export function parseQuick(text: string, today: ISODate, weekFirst: WeekFirst): QuickParse {
  const out: QuickParse = { title: "", start: "", due: "", tokens: [] };
  const dates: ISODate[] = [];
  const year = toDate(today).getFullYear();
  let span = 0;
  let rest = ` ${text} `;

  // 읽은 말은 같은 길이의 빈칸으로 바꾼다. 남은 글의 자리가 입력한 글의 자리와 같아야 읽은 말의 자리(tokens)를 적을 수 있다.
  const take = (pattern: RegExp, found: (m: RegExpExecArray) => void) => {
    for (const m of [...rest.matchAll(pattern)]) {
      found(m);
      // 앞에 붙인 빈칸 한 칸만큼 당긴다. 날짜 표현 끝에 딸려 온 빈칸은 뺀다.
      out.tokens.push({ from: m.index - 1, to: m.index - 1 + m[0].trimEnd().length });
      rest = rest.slice(0, m.index) + " ".repeat(m[0].length) + rest.slice(m.index + m[0].length);
    }
  };

  take(DATE_PATTERN, (m) => {
    dates.push(resolveDate({ word: m[1]!, next: !!m[2], wd: m[3], month: m[4] ?? m[6], day: m[5] ?? m[7] }, today, year, weekFirst));
  });
  take(SPAN_PATTERN, (m) => {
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
 * 글에서 날짜로 읽은 말을 지운다 (버튼으로 날짜를 고르면 글에 적은 날짜는 필요 없다).
 * 날짜로 읽은 말이 없으면 글을 건드리지 않는다.
 * 지운 자리 양옆이 이어져 새로 읽히는 말("12월 내일 5일" 의 "12월 5일")이 생기면 그것도 지운다.
 */
export function stripDates(text: string, today: ISODate, weekFirst: WeekFirst): string {
  // 지울 때마다 글이 짧아지므로 반드시 끝난다.
  for (;;) {
    const { tokens } = parseQuick(text, today, weekFirst);
    if (tokens.length === 0) return text;
    let out = " ";
    let at = 0;
    for (const t of tokens) {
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

/** 빠른 입력에서 저장할 일정 */
export interface QuickSchedule {
  start: ISODate | "";
  due: ISODate | "";
  time: string;
  dueTime: string;
}

/**
 * 빠른 입력에서 저장할 일정을 정한다. 글에 적은 날짜(typed)가 먼저고, 없으면 단추로 고른 날짜(picked)다.
 * 날짜가 없으면 시각도 없다. 종료 시각은 시작 시각이 있어야 하고, 하루짜리인데 시작보다 이르면(기간을 하루로 줄인 경우) 뺀다.
 * 종료 시각 규칙은 Go 의 TaskInput.Normalized 와 같다.
 */
export function quickSchedule(
  typed: { start: ISODate | ""; due: ISODate | "" },
  picked: { start: ISODate | ""; due: ISODate | "" },
  pickedTime: string,
  pickedDueTime: string,
): QuickSchedule {
  const start = typed.start || picked.start;
  const due = typed.start ? typed.due : picked.due || start;
  const time = start ? pickedTime : "";
  const dueTime = !time || (start === due && pickedDueTime < time) ? "" : pickedDueTime;
  return { start, due, time, dueTime };
}

/**
 * 빠른 입력의 달력에서 date 를 눌렀을 때의 새 기간과, 이어서 받을 칸(next). next 가 null 이면 달력을 닫는다.
 * date 가 빈 글자(「지우기」)이거나 기간 스위치가 꺼져 있으면 그날 하루를 고른다.
 * 마감일을 받는 중이면 마감일만 바꾼다 (달력이 시작일보다 이른 날을 막는다).
 * 시작일을 받는 중이면, 옮긴 시작일 뒤에 마감일이 남을 때만 기간을 그대로 두고 닫는다. 아니면 하루로 두고 이어서 마감일을 받는다.
 */
export function pickQuickDate(
  current: { start: ISODate | ""; due: ISODate | "" },
  date: ISODate | "",
  ranging: boolean,
  target: "start" | "due",
): { start: ISODate | ""; due: ISODate | ""; next: "due" | null } {
  if (date === "" || !ranging) return { start: date, due: date, next: null };
  if (target === "due") return { start: current.start, due: date, next: null };
  const keep = current.start !== current.due && current.due > date;
  return keep ? { start: date, due: current.due, next: null } : { start: date, due: date, next: "due" };
}
