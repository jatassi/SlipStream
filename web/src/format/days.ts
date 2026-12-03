/** A date without a time or zone, such as "2026-11-17", which no browser offset shifts. */
export type IsoDay = string & { readonly __isoDay: unique symbol };

export type Month = { readonly year: number; readonly month: number };

const dayMs = 86_400_000;
const isoPattern = /^\d{4}-\d{2}-\d{2}$/u;

export function isoDay(text: string): IsoDay {
  if (!isoPattern.test(text)) {
    throw new Error(`${text} is not a day`);
  }
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the pattern above is what makes an IsoDay
  return text as IsoDay;
}

const msOf = (day: IsoDay) => Date.parse(`${day}T00:00:00Z`);
const dayAt = (ms: number) => isoDay(new Date(ms).toISOString().slice(0, 10));

export const addDays = (day: IsoDay, days: number): IsoDay => dayAt(msOf(day) + days * dayMs);

export const daysBetween = (from: IsoDay, to: IsoDay): number =>
  Math.round((msOf(to) - msOf(from)) / dayMs);

export function monthOf(day: IsoDay): Month {
  const at = new Date(msOf(day));
  return { year: at.getUTCFullYear(), month: at.getUTCMonth() + 1 };
}

export const addMonths = ({ year, month }: Month, months: number): Month => {
  const at = new Date(Date.UTC(year, month - 1 + months, 1));
  return { year: at.getUTCFullYear(), month: at.getUTCMonth() + 1 };
};

/** "2026-11", as a month's address names it. */
export const monthKey = ({ year, month }: Month): string =>
  `${String(year)}-${String(month).padStart(2, "0")}`;

/** The day's weekday, 0 for Sunday to 6 for Saturday. */
const weekdayOf = (day: IsoDay): number => new Date(msOf(day)).getUTCDay();

/** The month grid's six weeks: the first day shown, and the day after the last, 42 days on. */
export function monthSpan(
  { year, month }: Month,
  firstWeekday: number,
): { from: IsoDay; to: IsoDay } {
  const first = dayAt(Date.UTC(year, month - 1, 1));
  const from = addDays(first, -((weekdayOf(first) - firstWeekday + 7) % 7));
  return { from, to: addDays(from, 42) };
}

/** The browser's own day, the Calendar's guess until the Controller names its day. */
export function browserToday(now = new Date()): IsoDay {
  return dayAt(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()));
}

const formatter = (options: Intl.DateTimeFormatOptions) =>
  new Intl.DateTimeFormat(undefined, { ...options, timeZone: "UTC" });

const fullDate = formatter({ day: "numeric", month: "long", year: "numeric" });
const shortDate = formatter({ day: "numeric", month: "short", year: "numeric" });
const monthYear = formatter({ month: "long", year: "numeric" });
const dayMonth = formatter({ day: "numeric", month: "long" });
const longDay = formatter({ weekday: "long", day: "numeric", month: "long" });
const longDayYear = formatter({
  weekday: "long",
  day: "numeric",
  month: "long",
  year: "numeric",
});
const shortMonth = formatter({ month: "short", year: "numeric" });
const shortWeekday = formatter({ weekday: "short" });
const longWeekday = formatter({ weekday: "long" });

/** A day without its year, in the browser's words: "19 November". */
export const dayMonthWords = (year: number, month: number, day: number): string =>
  dayMonth.format(new Date(Date.UTC(year, month - 1, day)));

/** The day an instant falls on in UTC, such as a commit's: "Nov 19, 2026". */
export const utcDayWords = (at: string): string => shortDate.format(new Date(at));

/** A stored date at the source's precision, a day, a month or a year, in the browser's words. */
export function dayWords(date: string): string {
  const [year, monthPart, dayPart] = date.split("-").map(Number);
  if (year === undefined || monthPart === undefined) {
    return date;
  }
  const at = new Date(Date.UTC(year, monthPart - 1, dayPart ?? 1));
  return dayPart === undefined ? monthYear.format(at) : fullDate.format(at);
}

/** A stored date at the source's precision in a column's short words: "Apr 9, 2021", "Apr 2021" or "2021". */
export function shortDayWords(date: string): string {
  const [year = 0, month, day] = date.split("-").map(Number);
  if (month === undefined) {
    return String(year);
  }
  const at = new Date(Date.UTC(year, month - 1, day ?? 1));
  return day === undefined ? shortMonth.format(at) : shortDate.format(at);
}

const localDay = new Intl.DateTimeFormat(undefined, {
  day: "numeric",
  month: "short",
  year: "numeric",
});

/** The day an instant falls on in the person's zone: "Nov 19, 2026". */
export const localDayWords = (at: Date): string => localDay.format(at);

export const monthWords = ({ year, month }: Month): string =>
  monthYear.format(new Date(Date.UTC(year, month - 1, 1)));

/** "Tuesday 17 November", with the year when it isn't `today`'s. */
export const calendarDayWords = (day: IsoDay, today: IsoDay): string =>
  (monthOf(day).year === monthOf(today).year ? longDay : longDayYear).format(new Date(msOf(day)));

/** "14 November and 26 December", with each year when the two days' years differ. */
export function betweenWords(first: IsoDay, last: IsoDay): string {
  const words = monthOf(first).year === monthOf(last).year ? dayMonth : fullDate;
  return `${words.format(new Date(msOf(first)))} and ${words.format(new Date(msOf(last)))}`;
}

/** "14 November to 26 December 2026", with the first day's year too when the two years differ. */
export function spanWords(first: IsoDay, last: IsoDay): string {
  const words = monthOf(first).year === monthOf(last).year ? dayMonth : fullDate;
  return `${words.format(new Date(msOf(first)))} to ${fullDate.format(new Date(msOf(last)))}`;
}

const shortDay = formatter({ day: "numeric", month: "short" });

/**
 * The day something comes out: "Mar 14" this year and "Mar 14, 2099" in
 * another as a tag, and "March 14, 2099" inside a sentence.
 */
export function outDayWords(day: IsoDay, today: IsoDay, form: "tag" | "sentence"): string {
  const at = new Date(msOf(day));
  if (form === "sentence") {
    return fullDate.format(at);
  }
  return (monthOf(day).year === monthOf(today).year ? shortDay : shortDate).format(at);
}

const zoneDays = new Map<string, Intl.DateTimeFormat>();

/** The day it is in a time zone, such as the Controller's. */
export function todayIn(zone: string, now = new Date()): IsoDay {
  const known = zoneDays.get(zone);
  const format =
    known ??
    new Intl.DateTimeFormat("en-US", {
      timeZone: zone,
      year: "numeric",
      month: "numeric",
      day: "numeric",
    });
  zoneDays.set(zone, format);
  const parts = format.formatToParts(now);
  const part = (type: Intl.DateTimeFormatPartTypes) =>
    Number(parts.find((each) => each.type === type)?.value);
  return dayAt(Date.UTC(part("year"), part("month") - 1, part("day")));
}

/** The weekday's short and long names, "Tue" and "Tuesday". */
export function weekdayNames(day: IsoDay): { short: string; long: string } {
  const at = new Date(msOf(day));
  return { short: shortWeekday.format(at), long: longWeekday.format(at) };
}

type WeekInfo = { readonly firstDay: number };
type WithWeekInfo = Intl.Locale & {
  readonly getWeekInfo?: () => WeekInfo;
  readonly weekInfo?: WeekInfo;
};

const monday = 1;

/** The locale's first day of the week, 0 for Sunday to 6, and Monday when the browser can't say. */
export function weekStart(locale = navigator.language): number {
  const tagged: WithWeekInfo = new Intl.Locale(locale);
  const info = tagged.getWeekInfo?.() ?? tagged.weekInfo;
  return info === undefined ? monday : info.firstDay % 7;
}
