import type { Problem } from "./problem.ts";
import type { SearchRequestable422Code } from "./searchRequestable422Code.ts";

export type SearchRequestable422 = Problem & {
  code?: SearchRequestable422Code;
};
