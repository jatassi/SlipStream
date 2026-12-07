import type { PatchIntakeRun500Code } from "./patchIntakeRun500Code.ts";
import type { Problem } from "./problem.ts";

export type PatchIntakeRun500 = Problem & {
  code?: PatchIntakeRun500Code;
};
