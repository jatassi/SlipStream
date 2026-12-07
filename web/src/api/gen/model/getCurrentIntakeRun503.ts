import type { GetCurrentIntakeRun503Code } from "./getCurrentIntakeRun503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCurrentIntakeRun503 = Problem & {
  code?: GetCurrentIntakeRun503Code;
  until?: string;
};
