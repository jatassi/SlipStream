import type { GetWorkSearching503Code } from "./getWorkSearching503Code.ts";
import type { Problem } from "./problem.ts";

export type GetWorkSearching503 = Problem & {
  code?: GetWorkSearching503Code;
  until?: string;
};
