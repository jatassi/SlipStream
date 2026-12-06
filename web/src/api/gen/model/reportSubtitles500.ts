import type { Problem } from "./problem.ts";
import type { ReportSubtitles500Code } from "./reportSubtitles500Code.ts";

export type ReportSubtitles500 = Problem & {
  code?: ReportSubtitles500Code;
};
