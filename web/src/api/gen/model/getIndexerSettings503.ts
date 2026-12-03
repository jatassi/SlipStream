import type { GetIndexerSettings503Code } from "./getIndexerSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetIndexerSettings503 = Problem & {
  code?: GetIndexerSettings503Code;
  until?: string;
};
