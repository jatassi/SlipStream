import type { Problem } from "./problem.ts";
import type { StopTrashTracking500Code } from "./stopTrashTracking500Code.ts";

export type StopTrashTracking500 = Problem & {
  code?: StopTrashTracking500Code;
};
