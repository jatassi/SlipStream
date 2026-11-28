import type { Problem } from "./problem.ts";
import type { SearchRequestable500Code } from "./searchRequestable500Code.ts";

export type SearchRequestable500 = Problem & {
  code?: SearchRequestable500Code;
};
