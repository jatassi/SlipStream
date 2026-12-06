import type { Problem } from "./problem.ts";
import type { ReportSubtitles401Code } from "./reportSubtitles401Code.ts";

export type ReportSubtitles401 = Problem & {
  code?: ReportSubtitles401Code;
};
