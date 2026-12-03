import type { PlanRoles503Code } from "./planRoles503Code.ts";
import type { Problem } from "./problem.ts";

export type PlanRoles503 = Problem & {
  code?: PlanRoles503Code;
  until?: string;
};
