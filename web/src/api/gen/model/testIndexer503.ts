import type { Problem } from "./problem.ts";
import type { TestIndexer503Code } from "./testIndexer503Code.ts";

export type TestIndexer503 = Problem & {
  code?: TestIndexer503Code;
  until?: string;
};
