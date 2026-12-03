import type { Problem } from "./problem.ts";
import type { SearchSubtitle503Code } from "./searchSubtitle503Code.ts";

export type SearchSubtitle503 = Problem & {
  code?: SearchSubtitle503Code;
  until?: string;
};
