import type { ClearHistory503Code } from "./clearHistory503Code.ts";
import type { Problem } from "./problem.ts";

export type ClearHistory503 = Problem & {
  code?: ClearHistory503Code;
  until?: string;
};
