import type { GetAddress503Code } from "./getAddress503Code.ts";
import type { Problem } from "./problem.ts";

export type GetAddress503 = Problem & {
  code?: GetAddress503Code;
  until?: string;
};
