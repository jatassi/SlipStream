import type { Problem } from "./problem.ts";
import type { SearchRequestable401Code } from "./searchRequestable401Code.ts";

export type SearchRequestable401 = Problem & {
  code?: SearchRequestable401Code;
};
