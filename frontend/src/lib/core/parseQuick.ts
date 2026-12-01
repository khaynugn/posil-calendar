import { addDays, diffDays, fmt, toDate, weekStart, weekday, WEEKDAYS, type ISODate, type WeekFirst } from "./dates";

/** 한 줄 입력을 풀어낸 결과. 날짜가 없으면 start · due 가 빈 글자다. */
export interface QuickParse {
  title: string;
  start: ISODate | "";
  due: ISODate | "";
  /** 1 높음, 2 보통, 3 낮음 */
  prio: 1 | 2 | 3;
  /** '#' 로 적은 칩 이름들 */
  chips: string[];
}

const PRIO = { 높음: 1, 보통: 2, 낮음: 3 } as const;
const RELATIVE_DAYS = ["오늘", "내일", "모레"];

// 날짜 표현: 오늘 · 내일 · 모레, (다음주) X요일, M/D, M월 D일. 뒤에 '부터' · '까지' 가 붙을 수 있다.
// 앞뒤가 공백이나 '~' 일 때만 날짜로 본다 ("오늘의집" 같은 낱말을 날짜로 오해하지 않기 위해).
const DATE_PATTERN =
  /(?<=[\s~])(오늘|내일|모레|(다음\s?주\s?)?([월화수목금토일])요일|(\d{1,2})\/(\d{1,2})|(\d{1,2})월\s?(\d{1,2})일)\s?(?:부터|까지)?(?=[\s~])/g;

/**
 * 한 줄 입력을 제목 · 기간 · 우선순위 · 칩으로 나눈다.
 * 예: "금요일까지 견적 비교 !높음 #구매", "12/8~12/10 VM 테스트", "내일 3일간 가이드 보완"
 */
export function parseQuick(text: string, today: ISODate, weekFirst: WeekFirst): QuickParse {
  const out: QuickParse = { title: "", start: "", due: "", prio: 2, chips: [] };
  const dates: ISODate[] = [];
  const year = toDate(today).getFullYear();
  let span = 0;
  let rest = ` ${text} `;

  rest = rest.replace(/\s#([^\s#!]+)/g, (_, chip: string) => {
    if (!out.chips.includes(chip)) out.chips.push(chip);
    return " ";
  });
  rest = rest.replace(/\s!(높음|보통|낮음)?(?=\s)/g, (_, word?: keyof typeof PRIO) => {
    out.prio = PRIO[word ?? "높음"];
    return " ";
  });
  rest = rest.replace(DATE_PATTERN, (_m, word: string, next?: string, wd?: string, m1?: string, d1?: string, m2?: string, d2?: string) => {
    dates.push(resolveDate({ word, next: !!next, wd, month: m1 ?? m2, day: d1 ?? d2 }, today, year, weekFirst));
    return " ";
  });
  rest = rest
    .replace(/(\d{1,2})일\s?(?:간|동안)/, (_, n: string) => {
      span = Number(n);
      return " ";
    })
    .replace(/\s~\s/g, " ");

  const first = dates.sort()[0];
  if (first) {
    out.start = first;
    out.due = dates.length > 1 ? dates[dates.length - 1]! : addDays(first, Math.max(0, span - 1));
  } else if (span) {
    out.start = today;
    out.due = addDays(today, span - 1);
  }
  out.title = rest.replace(/\s+/g, " ").trim();
  return out;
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
