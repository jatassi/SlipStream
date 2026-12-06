import type { SubtitlesSubtitleReporterProblem } from "./subtitlesSubtitleReporterProblem.ts";

export interface SubtitlesSubtitleReporter {
  at: string;
  /**
   * Null when the Account is gone
   * @nullable
   */
  name: string | null;
  /** @nullable */
  note: string | null;
  /** This Account opened the report; the others joined it */
  opened: boolean;
  problem: SubtitlesSubtitleReporterProblem;
}
