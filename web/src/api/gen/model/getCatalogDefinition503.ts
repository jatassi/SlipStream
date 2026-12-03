import type { GetCatalogDefinition503Code } from "./getCatalogDefinition503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCatalogDefinition503 = Problem & {
  code?: GetCatalogDefinition503Code;
  until?: string;
};
