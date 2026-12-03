import type { Problem } from "./problem.ts";
import type { UpdateNodeSettings503Code } from "./updateNodeSettings503Code.ts";

export type UpdateNodeSettings503 = Problem & {
  code?: UpdateNodeSettings503Code;
  until?: string;
};
