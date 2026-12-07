import type { PatchIntakeRun404Code } from "./patchIntakeRun404Code.ts";
import type { Problem } from "./problem.ts";

export type PatchIntakeRun404 = Problem & {
  code?: PatchIntakeRun404Code;
};
