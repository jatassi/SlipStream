import type { Problem } from "./problem.ts";
import type { SetRoles503Code } from "./setRoles503Code.ts";

export type SetRoles503 = Problem & {
  code?: SetRoles503Code;
  until?: string;
};
