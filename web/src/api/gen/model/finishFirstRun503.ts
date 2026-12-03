import type { FinishFirstRun503Code } from "./finishFirstRun503Code.ts";
import type { Problem } from "./problem.ts";

export type FinishFirstRun503 = Problem & {
  code?: FinishFirstRun503Code;
  until?: string;
};
