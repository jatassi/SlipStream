import type { Problem } from "./problem.ts";
import type { RollBack401Code } from "./rollBack401Code.ts";

export type RollBack401 = Problem & {
  code?: RollBack401Code;
};
