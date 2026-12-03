import type { DeleteCut503Code } from "./deleteCut503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteCut503 = Problem & {
  code?: DeleteCut503Code;
  until?: string;
};
