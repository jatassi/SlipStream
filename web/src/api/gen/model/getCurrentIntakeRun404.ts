import type { GetCurrentIntakeRun404Code } from "./getCurrentIntakeRun404Code.ts";
import type { Problem } from "./problem.ts";

export type GetCurrentIntakeRun404 = Problem & {
  code?: GetCurrentIntakeRun404Code;
};
