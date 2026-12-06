import type { Problem } from "./problem.ts";
import type { ReportSubtitles422Code } from "./reportSubtitles422Code.ts";

export type ReportSubtitles422 = Problem & {
  code?: ReportSubtitles422Code;
};
