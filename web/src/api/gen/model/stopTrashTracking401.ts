import type { Problem } from "./problem.ts";
import type { StopTrashTracking401Code } from "./stopTrashTracking401Code.ts";

export type StopTrashTracking401 = Problem & {
  code?: StopTrashTracking401Code;
};
