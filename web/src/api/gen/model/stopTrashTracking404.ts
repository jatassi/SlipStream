import type { Problem } from "./problem.ts";
import type { StopTrashTracking404Code } from "./stopTrashTracking404Code.ts";

export type StopTrashTracking404 = Problem & {
  code?: StopTrashTracking404Code;
};
