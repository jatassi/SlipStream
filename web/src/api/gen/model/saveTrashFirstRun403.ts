import type { Problem } from "./problem.ts";
import type { SaveTrashFirstRun403Code } from "./saveTrashFirstRun403Code.ts";

export type SaveTrashFirstRun403 = Problem & {
  code?: SaveTrashFirstRun403Code;
};
