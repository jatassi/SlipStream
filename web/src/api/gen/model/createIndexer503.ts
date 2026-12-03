import type { CreateIndexer503Code } from "./createIndexer503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateIndexer503 = Problem & {
  code?: CreateIndexer503Code;
  until?: string;
};
