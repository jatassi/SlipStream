import type { CreateCut503Code } from "./createCut503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateCut503 = Problem & {
  code?: CreateCut503Code;
  until?: string;
};
