import type { Problem } from "./problem.ts";
import type { ReportSubtitles403Code } from "./reportSubtitles403Code.ts";

export type ReportSubtitles403 = Problem & {
  code?: ReportSubtitles403Code;
};
