import type { SubtitlesFileSubtitles } from "./subtitlesFileSubtitles.ts";
import type { SubtitlesSubtitleReport } from "./subtitlesSubtitleReport.ts";

export interface SubtitlesWorkSubtitles {
  files: SubtitlesFileSubtitles[];
  /** The Work's open subtitle reports */
  reports: SubtitlesSubtitleReport[];
}
