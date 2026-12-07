import type { PatchIntakeRun401Code } from "./patchIntakeRun401Code.ts";
import type { Problem } from "./problem.ts";

export type PatchIntakeRun401 = Problem & {
  code?: PatchIntakeRun401Code;
};
