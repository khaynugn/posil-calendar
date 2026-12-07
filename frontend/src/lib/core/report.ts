// 업무 보고 글 만들기. 기간 안에 끝낸 일, 진행 중인 일(메모 포함), 멈춘 일, 다음 할 일을 글로 정리한다.
import { addDays, md, mdw, weekStart, type ISODate, type WeekFirst } from "./dates";
import { checkProgress, isDone, isEvent, STATUS, type TaskLike } from "./tasks";

export type ReportRange = "today" | "week" | "last" | "year" | "custom";
export type ReportGroup = "status" | "chip";

export interface ReportOptions {
  range: ReportRange;
  /** range 가 custom 일 때의 기간. 앞뒤가 뒤집혀 있어도 된다 */
  from: ISODate;
  to: ISODate;
  /** 상태별로 묶을지, 칩별로 묶을지 */
  group: ReportGroup;
  /** 마크다운 제목 기호(#)를 쓸지 */
  markdown: boolean;
}

/** 보고에 필요한 업무의 모양. 화면의 Task 가 그대로 들어온다. */
export interface ReportTask extends TaskLike {
  holdReason: string;
  logs: { date: ISODate; text: string; auto: boolean }[];
}

export interface Report {
  text: string;
  counts: { done: number; doing: number; hold: number };
  /** 실제로 본 기간 */
  range: [from: ISODate, to: ISODate];
}

/** 보고 기간의 시작일과 마지막 날 */
export function reportRange(o: ReportOptions, today: ISODate, weekFirst: WeekFirst): [ISODate, ISODate] {
  const ws = weekStart(today, weekFirst);
  switch (o.range) {
    case "today":
      return [today, today];
    case "week":
      return [ws, addDays(ws, 6)];
    case "last":
      return [addDays(ws, -7), addDays(ws, -1)];
    case "year":
      return [`${today.slice(0, 4)}-01-01`, `${today.slice(0, 4)}-12-31`];
    case "custom":
      return o.from <= o.to ? [o.from, o.to] : [o.to, o.from];
  }
}

/**
 * 보고 글을 만든다.
 * @param chipName 칩 번호를 이름으로 바꾼다
 * @param isOff 쉬는 날인지. 「오늘」 보고의 "다음 할 일"은 다음 근무일 것을 적는다
 */
export function buildReport(
  tasks: ReportTask[],
  chipName: (id: number) => string,
  o: ReportOptions,
  today: ISODate,
  weekFirst: WeekFirst,
  isOff: (d: ISODate) => boolean,
): Report {
  const [from, to] = reportRange(o, today, weekFirst);
  const ws = weekStart(today, weekFirst);
  const inRange = (d: string) => d !== "" && d >= from && d <= to;
  const overlaps = (t: ReportTask, a: ISODate, b: ISODate) => t.start !== "" && t.start <= b && t.due >= a;
  const notesOf = (t: ReportTask) => t.logs.filter((l) => !l.auto && inRange(l.date));

  const done = tasks.filter((t) => isDone(t) && inRange(t.doneAt));
  // 진행 중: 기간에 걸쳐 있거나, 기간 안에 남긴 메모가 있는 것
  const doing = tasks.filter((t) => t.status === STATUS.doing && (overlaps(t, from, to) || notesOf(t).length > 0));
  const hold = tasks.filter((t) => t.status === STATUS.hold);

  // 다음 할 일: 오늘 보고면 다음 근무일, 이번 주 보고면 다음 주, 지난 주 보고면 이번 주
  let nextDay = addDays(today, 1);
  while (isOff(nextDay)) nextDay = addDays(nextDay, 1);
  const upcoming: Partial<Record<ReportRange, [ISODate, ISODate, string]>> = {
    today: [nextDay, nextDay, `${mdw(nextDay)} 할 일`],
    week: [addDays(ws, 7), addDays(ws, 13), "다음 주 할 일"],
    last: [ws, addDays(ws, 6), "이번 주 할 일"],
  };
  const nextSpan = upcoming[o.range];
  // 일정(반차 · 회의 등)은 상태가 늘 대기라 할 일로 치지 않는다
  const next = nextSpan ? tasks.filter((t) => !isEvent(t) && t.status === STATUS.todo && overlaps(t, nextSpan[0], nextSpan[1])) : [];

  const heading = (s: string) => (o.markdown ? "## " : "■ ") + s;
  const tag = (t: ReportTask) => (t.chipIds.length ? `[${t.chipIds.map(chipName).join("·")}] ` : "");
  const notes = (t: ReportTask) => notesOf(t).map((l) => `  · ${md(l.date)} ${l.text}`);
  const progress = (t: ReportTask) => (t.checks.length ? `${checkProgress(t).percent}%` : "");

  const names: Record<ReportRange, string> = {
    today: "오늘 한 일",
    week: "이번 주 한 일",
    last: "지난 주 한 일",
    year: `${today.slice(0, 4)}년 한 일`,
    custom: "한 일",
  };
  const out = [`${o.markdown ? "# " : ""}${names[o.range]}  ${from === to ? mdw(from) : `${mdw(from)} ~ ${mdw(to)}`}`, ""];

  if (done.length + doing.length + hold.length === 0) {
    out.push("이 기간에 기록된 일이 없습니다.", "");
  } else if (o.group === "chip") {
    const groups = new Map<string, string[]>();
    const put = (t: ReportTask, label: string, extra: string[] = []) => {
      const key = t.chipIds[0] === undefined ? "기타" : chipName(t.chipIds[0]);
      groups.set(key, [...(groups.get(key) ?? []), `- ${t.title} (${label})`, ...extra]);
    };
    done.forEach((t) => put(t, "완료"));
    doing.forEach((t) => put(t, `진행 ${progress(t) || "중"}`, notes(t)));
    hold.forEach((t) => put(t, `멈춤${t.holdReason ? `: ${t.holdReason}` : ""}`, notes(t)));
    groups.forEach((lines, key) => out.push(heading(key), ...lines, ""));
  } else {
    if (done.length) out.push(heading(`완료 (${done.length}건)`), ...done.map((t) => `- ${tag(t)}${t.title}`), "");
    if (doing.length) {
      out.push(heading(`진행 중 (${doing.length}건)`));
      for (const t of doing) out.push(`- ${tag(t)}${t.title}${progress(t) ? ` (${progress(t)})` : ""}`, ...notes(t));
      out.push("");
    }
    if (hold.length) {
      out.push(heading(`멈춤 (${hold.length}건)`), ...hold.map((t) => `- ${tag(t)}${t.title}${t.holdReason ? `: ${t.holdReason}` : ""}`), "");
    }
  }
  if (nextSpan && next.length) {
    out.push(heading(nextSpan[2]), ...next.map((t) => `- ${tag(t)}${t.title}${t.due > nextSpan[1] ? ` (~${md(t.due)})` : ""}`), "");
  }

  return { text: out.join("\n").trimEnd(), counts: { done: done.length, doing: doing.length, hold: hold.length }, range: [from, to] };
}
