import type { Problem } from "./problem.ts";
import type { UpdateIndexerSettings503Code } from "./updateIndexerSettings503Code.ts";

export type UpdateIndexerSettings503 = Problem & {
  code?: UpdateIndexerSettings503Code;
  until?: string;
};
