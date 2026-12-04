import type { Problem } from "./problem.ts";
import type { SaveTrashFirstRun401Code } from "./saveTrashFirstRun401Code.ts";

export type SaveTrashFirstRun401 = Problem & {
  code?: SaveTrashFirstRun401Code;
};
