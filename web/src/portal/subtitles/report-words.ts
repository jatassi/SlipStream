import type { SubtitlesMemberSubtitleLanguage } from "../../api/gen/model";
import { capital, languageOf, subtitleOf } from "../../subtitles/work-words";
import type { Problem } from "./report-form";

export function problemLabel(problem: Problem, noun: string): string {
  return {
    out_of_sync: "Out of sync",
    wrong_language: "Wrong language",
    wrong_item: `Wrong ${noun}`,
    bad_text: "Garbled or missing lines",
    missing: "No subtitles",
  }[problem];
}

/** "Report English subtitles", for the one language left to report. */
export const reportOneWords = (language: SubtitlesMemberSubtitleLanguage): string =>
  `Report ${subtitleOf(language)}s`;

const both = new Intl.ListFormat("en", { type: "conjunction" });

/** "English subtitles reported", or null while this Member is on no open report of the Item. */
export function reportedLine(languages: readonly SubtitlesMemberSubtitleLanguage[]): string | null {
  const reported = languages.filter((language) => language.reported);
  if (reported.length === 0) {
    return null;
  }
  const names = reported.map(
    ({ language, forced }) => `${forced ? "forced " : ""}${languageOf(language)}`,
  );
  return capital(`${both.format(names)} subtitles reported`);
}
