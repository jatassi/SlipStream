import type { Problem } from "./problem.ts";
import type { UpdateHealthSettings503Code } from "./updateHealthSettings503Code.ts";

export type UpdateHealthSettings503 = Problem & {
  code?: UpdateHealthSettings503Code;
  until?: string;
};
