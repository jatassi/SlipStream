import type { Problem } from "./problem.ts";
import type { UpdateIndexer503Code } from "./updateIndexer503Code.ts";

export type UpdateIndexer503 = Problem & {
  code?: UpdateIndexer503Code;
  until?: string;
};
