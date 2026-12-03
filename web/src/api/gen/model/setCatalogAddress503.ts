import type { Problem } from "./problem.ts";
import type { SetCatalogAddress503Code } from "./setCatalogAddress503Code.ts";

export type SetCatalogAddress503 = Problem & {
  code?: SetCatalogAddress503Code;
  until?: string;
};
