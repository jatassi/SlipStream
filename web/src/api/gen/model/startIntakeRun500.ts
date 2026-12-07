import type { Problem } from "./problem.ts";
import type { StartIntakeRun500Code } from "./startIntakeRun500Code.ts";

export type StartIntakeRun500 = Problem & {
  code?: StartIntakeRun500Code;
};
