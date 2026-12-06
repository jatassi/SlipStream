import type { Problem } from "./problem.ts";
import type { ReportSubtitles404Code } from "./reportSubtitles404Code.ts";

export type ReportSubtitles404 = Problem & {
  code?: ReportSubtitles404Code;
};
