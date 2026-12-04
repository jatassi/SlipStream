import type { Problem } from "./problem.ts";
import type { SaveTrashFirstRun500Code } from "./saveTrashFirstRun500Code.ts";

export type SaveTrashFirstRun500 = Problem & {
  code?: SaveTrashFirstRun500Code;
};
