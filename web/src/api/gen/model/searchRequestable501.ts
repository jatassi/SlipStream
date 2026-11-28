import type { Problem } from "./problem.ts";
import type { SearchRequestable501Code } from "./searchRequestable501Code.ts";

export type SearchRequestable501 = Problem & {
  code?: SearchRequestable501Code;
};
