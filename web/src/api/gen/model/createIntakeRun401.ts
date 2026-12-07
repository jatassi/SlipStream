import type { CreateIntakeRun401Code } from "./createIntakeRun401Code.ts";
import type { Problem } from "./problem.ts";

export type CreateIntakeRun401 = Problem & {
  code?: CreateIntakeRun401Code;
};
