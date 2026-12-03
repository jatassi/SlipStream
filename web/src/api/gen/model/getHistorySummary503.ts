import type { GetHistorySummary503Code } from "./getHistorySummary503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHistorySummary503 = Problem & {
  code?: GetHistorySummary503Code;
  until?: string;
};
