import type { Problem } from "./problem.ts";
import type { RollBack500Code } from "./rollBack500Code.ts";

export type RollBack500 = Problem & {
  code?: RollBack500Code;
};
