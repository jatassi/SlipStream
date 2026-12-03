import type { PlanWorkRenames503Code } from "./planWorkRenames503Code.ts";
import type { Problem } from "./problem.ts";

export type PlanWorkRenames503 = Problem & {
  code?: PlanWorkRenames503Code;
  until?: string;
};
