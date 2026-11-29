import type { Problem } from "./problem.ts";
import type { RollBack422Code } from "./rollBack422Code.ts";

export type RollBack422 = Problem & {
  code?: RollBack422Code;
};
