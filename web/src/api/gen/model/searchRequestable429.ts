import type { Problem } from "./problem.ts";
import type { SearchRequestable429Code } from "./searchRequestable429Code.ts";

export type SearchRequestable429 = Problem & {
  code?: SearchRequestable429Code;
  seconds?: number;
};
