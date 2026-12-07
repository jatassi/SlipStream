import type { Problem } from "./problem.ts";
import type { StartIntakeRun404Code } from "./startIntakeRun404Code.ts";

export type StartIntakeRun404 = Problem & {
  code?: StartIntakeRun404Code;
};
