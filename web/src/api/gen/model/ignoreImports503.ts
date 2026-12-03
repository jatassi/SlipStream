import type { IgnoreImports503Code } from "./ignoreImports503Code.ts";
import type { Problem } from "./problem.ts";

export type IgnoreImports503 = Problem & {
  code?: IgnoreImports503Code;
  until?: string;
};
