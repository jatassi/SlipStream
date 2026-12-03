import type { GetWorkCells503Code } from "./getWorkCells503Code.ts";
import type { Problem } from "./problem.ts";

export type GetWorkCells503 = Problem & {
  code?: GetWorkCells503Code;
  until?: string;
};
