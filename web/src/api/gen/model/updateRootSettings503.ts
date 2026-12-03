import type { Problem } from "./problem.ts";
import type { UpdateRootSettings503Code } from "./updateRootSettings503Code.ts";

export type UpdateRootSettings503 = Problem & {
  code?: UpdateRootSettings503Code;
  until?: string;
};
