import type { Problem } from "./problem.ts";
import type { RollBack503Code } from "./rollBack503Code.ts";

export type RollBack503 = Problem & {
  code?: RollBack503Code;
  until?: string;
};
