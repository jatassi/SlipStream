import type { Problem } from "./problem.ts";
import type { StartIntakeRun422Code } from "./startIntakeRun422Code.ts";

export type StartIntakeRun422 = Problem & {
  code?: StartIntakeRun422Code;
  email?: string;
  /** The v1 user's id */
  person?: number;
  username?: string;
};
