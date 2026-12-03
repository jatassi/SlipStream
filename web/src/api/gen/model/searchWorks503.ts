import type { Problem } from "./problem.ts";
import type { SearchWorks503Code } from "./searchWorks503Code.ts";

export type SearchWorks503 = Problem & {
  code?: SearchWorks503Code;
  until?: string;
};
