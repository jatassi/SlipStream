import type { GetCurrentIntakeRun401Code } from "./getCurrentIntakeRun401Code.ts";
import type { Problem } from "./problem.ts";

export type GetCurrentIntakeRun401 = Problem & {
  code?: GetCurrentIntakeRun401Code;
};
