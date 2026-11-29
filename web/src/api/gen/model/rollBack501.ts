import type { Problem } from "./problem.ts";
import type { RollBack501Code } from "./rollBack501Code.ts";

export type RollBack501 = Problem & {
  code?: RollBack501Code;
};
