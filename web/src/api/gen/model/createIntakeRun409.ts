import type { CreateIntakeRun409Code } from "./createIntakeRun409Code.ts";
import type { Problem } from "./problem.ts";

export type CreateIntakeRun409 = Problem & {
  code?: CreateIntakeRun409Code;
};
