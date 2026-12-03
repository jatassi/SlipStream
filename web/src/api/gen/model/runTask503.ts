import type { Problem } from "./problem.ts";
import type { RunTask503Code } from "./runTask503Code.ts";

export type RunTask503 = Problem & {
  code?: RunTask503Code;
  until?: string;
};
