import type { CheckSystemHealth503Code } from "./checkSystemHealth503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckSystemHealth503 = Problem & {
  code?: CheckSystemHealth503Code;
  until?: string;
};
