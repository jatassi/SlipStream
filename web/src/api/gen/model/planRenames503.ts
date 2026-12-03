import type { PlanRenames503Code } from "./planRenames503Code.ts";
import type { Problem } from "./problem.ts";

export type PlanRenames503 = Problem & {
  code?: PlanRenames503Code;
  until?: string;
};
