import type { Problem } from "./problem.ts";
import type { SaveTrashFirstRun409Code } from "./saveTrashFirstRun409Code.ts";
import type { TargetsImpact } from "./targetsImpact.ts";

export type SaveTrashFirstRun409 = Problem & {
  code?: SaveTrashFirstRun409Code;
  impact?: TargetsImpact;
};
