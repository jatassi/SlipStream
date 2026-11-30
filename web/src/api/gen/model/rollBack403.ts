import type { Problem } from "./problem.ts";
import type { RollBack403Code } from "./rollBack403Code.ts";

export type RollBack403 = Problem & {
  code?: RollBack403Code;
};
