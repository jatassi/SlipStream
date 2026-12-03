import type { GetCounts503Code } from "./getCounts503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCounts503 = Problem & {
  code?: GetCounts503Code;
  until?: string;
};
