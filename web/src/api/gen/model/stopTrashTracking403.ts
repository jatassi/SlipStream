import type { Problem } from "./problem.ts";
import type { StopTrashTracking403Code } from "./stopTrashTracking403Code.ts";

export type StopTrashTracking403 = Problem & {
  code?: StopTrashTracking403Code;
};
