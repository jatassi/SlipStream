import type { Problem } from "./problem.ts";
import type { ReportSubtitles503Code } from "./reportSubtitles503Code.ts";

export type ReportSubtitles503 = Problem & {
  code?: ReportSubtitles503Code;
  until?: string;
};
