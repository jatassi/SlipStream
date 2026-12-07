import type { GetCurrentIntakeRun500Code } from "./getCurrentIntakeRun500Code.ts";
import type { Problem } from "./problem.ts";

export type GetCurrentIntakeRun500 = Problem & {
  code?: GetCurrentIntakeRun500Code;
};
