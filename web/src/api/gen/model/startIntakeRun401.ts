import type { Problem } from "./problem.ts";
import type { StartIntakeRun401Code } from "./startIntakeRun401Code.ts";

export type StartIntakeRun401 = Problem & {
  code?: StartIntakeRun401Code;
};
