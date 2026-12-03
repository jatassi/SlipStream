import type { GetIndexerCatalog503Code } from "./getIndexerCatalog503Code.ts";
import type { Problem } from "./problem.ts";

export type GetIndexerCatalog503 = Problem & {
  code?: GetIndexerCatalog503Code;
  until?: string;
};
