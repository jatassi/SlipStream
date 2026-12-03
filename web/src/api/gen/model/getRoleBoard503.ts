import type { GetRoleBoard503Code } from "./getRoleBoard503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRoleBoard503 = Problem & {
  code?: GetRoleBoard503Code;
  until?: string;
};
