import type { Problem } from "./problem.ts";
import type { SaveTrashFirstRun422Code } from "./saveTrashFirstRun422Code.ts";

export type SaveTrashFirstRun422 = Problem & {
  code?: SaveTrashFirstRun422Code;
};
