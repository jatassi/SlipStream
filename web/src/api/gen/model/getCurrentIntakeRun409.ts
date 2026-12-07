import type { GetCurrentIntakeRun409Code } from "./getCurrentIntakeRun409Code.ts";
import type { Problem } from "./problem.ts";

export type GetCurrentIntakeRun409 = Problem & {
  code?: GetCurrentIntakeRun409Code;
};
