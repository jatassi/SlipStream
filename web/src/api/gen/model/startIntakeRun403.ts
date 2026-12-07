import type { Problem } from "./problem.ts";
import type { StartIntakeRun403Code } from "./startIntakeRun403Code.ts";

export type StartIntakeRun403 = Problem & {
  code?: StartIntakeRun403Code;
};
