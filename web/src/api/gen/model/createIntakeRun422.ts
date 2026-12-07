import type { CreateIntakeRun422Code } from "./createIntakeRun422Code.ts";
import type { Problem } from "./problem.ts";

export type CreateIntakeRun422 = Problem & {
  code?: CreateIntakeRun422Code;
};
