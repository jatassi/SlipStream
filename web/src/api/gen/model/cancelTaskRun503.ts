import type { CancelTaskRun503Code } from "./cancelTaskRun503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelTaskRun503 = Problem & {
  code?: CancelTaskRun503Code;
  until?: string;
};
