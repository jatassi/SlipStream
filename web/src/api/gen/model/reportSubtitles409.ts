import type { Problem } from "./problem.ts";
import type { ReportSubtitles409Code } from "./reportSubtitles409Code.ts";

export type ReportSubtitles409 = Problem & {
  code?: ReportSubtitles409Code;
};
