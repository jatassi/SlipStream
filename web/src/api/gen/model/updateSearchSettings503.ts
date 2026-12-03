import type { Problem } from "./problem.ts";
import type { UpdateSearchSettings503Code } from "./updateSearchSettings503Code.ts";

export type UpdateSearchSettings503 = Problem & {
  code?: UpdateSearchSettings503Code;
  until?: string;
};
