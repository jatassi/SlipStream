import type { GetIndexer503Code } from "./getIndexer503Code.ts";
import type { Problem } from "./problem.ts";

export type GetIndexer503 = Problem & {
  code?: GetIndexer503Code;
  until?: string;
};
