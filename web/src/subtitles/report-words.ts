import type {
  SubtitlesSubtitleReport,
  SubtitlesSubtitleReporter,
  SubtitlesWantView,
} from "../api/gen/model";
import { countWords } from "../format";
import { capital, type Reading, stateLine, subtitleOf } from "./work-words";

type Report = Pick<SubtitlesSubtitleReport, "language" | "forced">;

const subtitlesOf = (report: Report) => `${subtitleOf(report)}s`;

/** "1 subtitle report is waiting for you", "3 subtitle reports are waiting for you". */
export const reportsWaitingWords = (count: number): string =>
  count === 1
    ? "1 subtitle report is waiting for you"
    : `${count} subtitle reports are waiting for you`;

/** "English subtitles on S02E03", or on the movie's file as its subtitle rows name it. */
export const reportSubject = (report: SubtitlesSubtitleReport, fileLabel: string): string =>
  `${capital(subtitlesOf(report))} on ${report.code === "" ? fileLabel : report.code}`;

const uploadWords =
  "SlipStream didn't download this subtitle file, so a report doesn't delete it. Mark it bad to delete it and search for another.";

const embeddedWords =
  "These subtitles are a track inside the file. Choose Don't count this track to search for a subtitle file.";

const hourSeconds = 60 * 60;
const daySeconds = 24 * hourSeconds;

/** Whole hours, at least 1, under a day, else whole days: "5 hours", "3 days". */
const afterWords = (seconds: number): string =>
  seconds < daySeconds
    ? countWords(Math.max(Math.floor(seconds / hourSeconds), 1), { one: "hour", many: "hours" })
    : countWords(Math.floor(seconds / daySeconds), { one: "day", many: "days" });

const listed = new Intl.ListFormat("en", { type: "conjunction" });

const storedReasons: {
  readonly [R in NonNullable<SubtitlesSubtitleReport["reason"]>]: (
    report: SubtitlesSubtitleReport,
  ) => string;
} = {
  has_subtitle: ({ servers }) =>
    servers.length === 0
      ? "A Member reported no subtitles, but this subtitle file is here."
      : `A Member reported no subtitles, but this subtitle file is here. SlipStream started a scan of this folder in ${listed.format(servers)}.`,
  reported_again: ({ replacedAfterSeconds }) =>
    `Reported again ${afterWords(replacedAfterSeconds ?? 0)} after SlipStream replaced these subtitles. Check them before you search again.`,
  not_wanted: () => "SlipStream no longer searches for these subtitles on this file.",
};

/** Why a report's stuck file waits for the Admin: its stored reason, else its subtitle's live state. */
export function reasonWords(
  report: SubtitlesSubtitleReport,
  stuck: SubtitlesWantView | undefined,
  reading: Reading,
): string {
  if (report.reason !== null) {
    return storedReasons[report.reason](report);
  }
  if (stuck === undefined) {
    return "";
  }
  const { kind, sidecar } = stuck.state;
  if (kind === "embedded") {
    return embeddedWords;
  }
  return sidecar?.source === "upload" || sidecar?.source === "found"
    ? uploadWords
    : stateLine(stuck, reading);
}

/** The Close report dialog's title, naming the episode by its code, else the movie. */
export const closeTitle = (report: SubtitlesSubtitleReport, workLabel: string): string =>
  `Close the report on ${subtitlesOf(report)} for ${report.code === "" ? workLabel : report.code}?`;

export const coversWords = (files: number): string => `The report covers ${files} files.`;

/** "Note for Sam", or "Note for the 3 Members". */
export function noteLabel(reporters: readonly SubtitlesSubtitleReporter[]): string {
  if (reporters.length > 1) return `Note for the ${reporters.length} Members`;
  const name = reporters[0]?.name;
  return name === undefined || name === null ? "Note for the Member" : `Note for ${name}`;
}

/** A reporter whose Account is gone. */
export const goneReporter = "A removed Account";
