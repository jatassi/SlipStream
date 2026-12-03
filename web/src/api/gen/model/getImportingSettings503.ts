import type { GetImportingSettings503Code } from "./getImportingSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetImportingSettings503 = Problem & {
  code?: GetImportingSettings503Code;
  until?: string;
};
