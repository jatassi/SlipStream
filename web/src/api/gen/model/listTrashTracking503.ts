import type { ListTrashTracking503Code } from "./listTrashTracking503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTrashTracking503 = Problem & {
  code?: ListTrashTracking503Code;
  until?: string;
};
