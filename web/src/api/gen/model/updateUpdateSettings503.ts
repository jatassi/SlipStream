import type { Problem } from "./problem.ts";
import type { UpdateUpdateSettings503Code } from "./updateUpdateSettings503Code.ts";

export type UpdateUpdateSettings503 = Problem & {
  code?: UpdateUpdateSettings503Code;
  until?: string;
};
