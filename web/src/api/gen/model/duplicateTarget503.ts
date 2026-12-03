import type { DuplicateTarget503Code } from "./duplicateTarget503Code.ts";
import type { Problem } from "./problem.ts";

export type DuplicateTarget503 = Problem & {
  code?: DuplicateTarget503Code;
  until?: string;
};
