import type { Problem } from "./problem.ts";
import type { SearchCatalog503Code } from "./searchCatalog503Code.ts";

export type SearchCatalog503 = Problem & {
  code?: SearchCatalog503Code;
  until?: string;
};
