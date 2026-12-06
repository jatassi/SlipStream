import type { Problem } from "./problem.ts";
import type { ReportSubtitles429Code } from "./reportSubtitles429Code.ts";

export type ReportSubtitles429 = Problem & {
  code?: ReportSubtitles429Code;
  /**
   * The subtitle reports a Member may file each day
   * @minimum 1
   */
  limit?: number;
  /** When the day's count starts again */
  resets?: string;
};
