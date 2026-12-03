import type { CheckFolder503Code } from "./checkFolder503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckFolder503 = Problem & {
  code?: CheckFolder503Code;
  until?: string;
};
