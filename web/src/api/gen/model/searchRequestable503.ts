import type { Problem } from "./problem.ts";
import type { SearchRequestable503Code } from "./searchRequestable503Code.ts";

export type SearchRequestable503 = Problem & {
  code?: SearchRequestable503Code;
  until?: string;
};
