import type { Problem } from "./problem.ts";
import type { SaveTrashFirstRun503Code } from "./saveTrashFirstRun503Code.ts";

export type SaveTrashFirstRun503 = Problem & {
  code?: SaveTrashFirstRun503Code;
  until?: string;
};
