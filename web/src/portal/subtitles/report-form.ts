import type {
  SubtitlesMemberSubtitleItem,
  SubtitlesMemberSubtitleLanguage,
  SubtitlesMemberSubtitles,
  SubtitlesSubtitleReportBodyProblem,
} from "../../api/gen/model";

export type Problem = SubtitlesSubtitleReportBodyProblem;

export const problems: readonly Problem[] = [
  "out_of_sync",
  "wrong_language",
  "wrong_item",
  "bad_text",
  "missing",
];

/** The day's limit a `report_limit` answer named, and when the count starts again. */
export type Refusal = { limit: number; resets: string };

export type ReportForm =
  | { kind: "one"; language: SubtitlesMemberSubtitleLanguage }
  | { kind: "several"; languages: SubtitlesMemberSubtitleLanguage[] }
  | ({ kind: "limit" } & Refusal);

/** "en" or "en-forced", the radio value of a language. */
export const languageKey = ({ language, forced }: SubtitlesMemberSubtitleLanguage): string =>
  forced ? `${language}-forced` : language;

export function reportForm(item: SubtitlesMemberSubtitleItem, refused: Refusal | null): ReportForm {
  if (refused !== null) {
    return { kind: "limit", ...refused };
  }
  const left = item.languages.filter(({ reported }) => !reported);
  const [only] = left;
  return only !== undefined && left.length === 1
    ? { kind: "one", language: only }
    : { kind: "several", languages: left };
}

/** The Item a Member can still report, or null when reports are off or every language is reported. */
export function reportable(
  read: SubtitlesMemberSubtitles,
  itemKey: string,
): SubtitlesMemberSubtitleItem | null {
  const item = read.items.find(({ key }) => key === itemKey);
  return read.off || item === undefined || item.languages.every(({ reported }) => reported)
    ? null
    : item;
}
