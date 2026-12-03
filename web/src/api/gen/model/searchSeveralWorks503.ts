import type { Problem } from "./problem.ts";
import type { SearchSeveralWorks503Code } from "./searchSeveralWorks503Code.ts";

export type SearchSeveralWorks503 = Problem & {
  code?: SearchSeveralWorks503Code;
  until?: string;
};
