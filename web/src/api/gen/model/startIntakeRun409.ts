import type { Problem } from "./problem.ts";
import type { StartIntakeRun409Code } from "./startIntakeRun409Code.ts";

export type StartIntakeRun409 = Problem & {
  code?: StartIntakeRun409Code;
  email?: string;
  /** The v1 user's id */
  person?: number;
  username?: string;
};
