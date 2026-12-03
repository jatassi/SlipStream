import type { ListSearches503Code } from "./listSearches503Code.ts";
import type { Problem } from "./problem.ts";

export type ListSearches503 = Problem & {
  code?: ListSearches503Code;
  until?: string;
};
