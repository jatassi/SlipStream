import type { Problem } from "./problem.ts";
import type { SearchWork503Code } from "./searchWork503Code.ts";

export type SearchWork503 = Problem & {
  code?: SearchWork503Code;
  until?: string;
};
