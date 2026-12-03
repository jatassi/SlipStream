import type { ListTargets503Code } from "./listTargets503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTargets503 = Problem & {
  code?: ListTargets503Code;
  until?: string;
};
