import type { Problem } from "./problem.ts";
import type { UpdateCut503Code } from "./updateCut503Code.ts";

export type UpdateCut503 = Problem & {
  code?: UpdateCut503Code;
  until?: string;
};
