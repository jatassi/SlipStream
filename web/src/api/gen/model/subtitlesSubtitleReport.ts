import type { SubtitlesSubtitleReporter } from "./subtitlesSubtitleReporter.ts";
import type { SubtitlesSubtitleReportReason } from "./subtitlesSubtitleReportReason.ts";
import type { SubtitlesSubtitleReportStage } from "./subtitlesSubtitleReportStage.ts";

export interface SubtitlesSubtitleReport {
  /** The Item's code, such as S02E03; empty for a movie */
  code: string;
  /**
   * The files the report holds
   * @minimum 1
   */
  files: number;
  forced: boolean;
  id: string;
  itemKey: string;
  language: string;
  /**
   * Why the stuck file waits for you, when its subtitle's state can't tell it
   * @nullable
   */
  reason: SubtitlesSubtitleReportReason;
  /**
   * How long after SlipStream replaced the subtitles the report came, for reported_again
   * @nullable
   */
  replacedAfterSeconds: number | null;
  /** In the order they filed */
  reporters: SubtitlesSubtitleReporter[];
  /** The Media Servers covering a has_subtitle file's root */
  servers: string[];
  stage: SubtitlesSubtitleReportStage;
  /**
   * The first file that waits for you
   * @nullable
   */
  stuckFile: string | null;
}
