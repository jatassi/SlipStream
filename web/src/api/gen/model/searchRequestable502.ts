import type { Problem } from "./problem.ts";
import type { SearchRequestable502Code } from "./searchRequestable502Code.ts";

export type SearchRequestable502 = Problem & {
  code?: SearchRequestable502Code;
};
