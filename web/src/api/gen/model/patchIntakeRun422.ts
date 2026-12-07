import type { PatchIntakeRun422Code } from "./patchIntakeRun422Code.ts";
import type { Problem } from "./problem.ts";

export type PatchIntakeRun422 = Problem & {
  code?: PatchIntakeRun422Code;
  email?: string;
  /** The v1 user's id */
  person?: number;
  username?: string;
};
