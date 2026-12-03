import type { GetImport503Code } from "./getImport503Code.ts";
import type { Problem } from "./problem.ts";

export type GetImport503 = Problem & {
  code?: GetImport503Code;
  until?: string;
};
