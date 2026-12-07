import type { PatchIntakeRun503Code } from "./patchIntakeRun503Code.ts";
import type { Problem } from "./problem.ts";

export type PatchIntakeRun503 = Problem & {
  code?: PatchIntakeRun503Code;
  until?: string;
};
