import type { Problem } from "./problem.ts";
import type { UpdateImportingSettings503Code } from "./updateImportingSettings503Code.ts";

export type UpdateImportingSettings503 = Problem & {
  code?: UpdateImportingSettings503Code;
  until?: string;
};
