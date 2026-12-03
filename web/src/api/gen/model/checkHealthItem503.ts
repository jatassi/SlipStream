import type { CheckHealthItem503Code } from "./checkHealthItem503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckHealthItem503 = Problem & {
  code?: CheckHealthItem503Code;
  until?: string;
};
