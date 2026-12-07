import type { PatchIntakeRun409Code } from "./patchIntakeRun409Code.ts";
import type { Problem } from "./problem.ts";

export type PatchIntakeRun409 = Problem & {
  code?: PatchIntakeRun409Code;
  email?: string;
  /** The v1 user's id */
  person?: number;
  username?: string;
};
