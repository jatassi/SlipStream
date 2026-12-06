import type { SubtitlesTriedOutcome } from "./subtitlesTriedOutcome.ts";

export interface SubtitlesTried {
  at: string;
  /**
   * Its timing match, in percent
   * @nullable
   */
  match: number | null;
  outcome: SubtitlesTriedOutcome;
  /**
   * The Member whose subtitle report marked it bad; null for a search's try or an Admin's mark
   * @nullable
   */
  reporter: string | null;
}
