import type { Problem } from "./problem.ts";
import type { UnignoreImports503Code } from "./unignoreImports503Code.ts";

export type UnignoreImports503 = Problem & {
  code?: UnignoreImports503Code;
  until?: string;
};
