import type { DuplicateCustomFormat503Code } from "./duplicateCustomFormat503Code.ts";
import type { Problem } from "./problem.ts";

export type DuplicateCustomFormat503 = Problem & {
  code?: DuplicateCustomFormat503Code;
  until?: string;
};
