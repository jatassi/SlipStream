import type { Problem } from "./problem.ts";
import type { SearchRequestable403Code } from "./searchRequestable403Code.ts";

export type SearchRequestable403 = Problem & {
  code?: SearchRequestable403Code;
};
