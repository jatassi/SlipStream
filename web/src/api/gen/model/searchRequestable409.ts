import type { Problem } from "./problem.ts";
import type { SearchRequestable409Code } from "./searchRequestable409Code.ts";

export type SearchRequestable409 = Problem & {
  code?: SearchRequestable409Code;
};
