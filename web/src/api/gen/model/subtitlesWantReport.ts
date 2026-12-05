import type { SubtitlesWantReportReason } from "./subtitlesWantReportReason.ts";
import type { SubtitlesWantReportState } from "./subtitlesWantReportState.ts";

export interface SubtitlesWantReport {
  id: string;
  /**
   * Why a stuck file waits for you, when its subtitle's state can't tell it
   * @nullable
   */
  reason: SubtitlesWantReportReason;
  /** Where this file of the report stands */
  state: SubtitlesWantReportState;
}
