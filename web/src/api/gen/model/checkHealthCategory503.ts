import type { CheckHealthCategory503Code } from "./checkHealthCategory503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckHealthCategory503 = Problem & {
  code?: CheckHealthCategory503Code;
  until?: string;
};
