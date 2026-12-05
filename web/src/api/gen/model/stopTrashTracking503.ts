import type { Problem } from "./problem.ts";
import type { StopTrashTracking503Code } from "./stopTrashTracking503Code.ts";

export type StopTrashTracking503 = Problem & {
  code?: StopTrashTracking503Code;
  until?: string;
};
