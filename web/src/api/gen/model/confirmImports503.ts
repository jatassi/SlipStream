import type { ConfirmImports503Code } from "./confirmImports503Code.ts";
import type { Problem } from "./problem.ts";

export type ConfirmImports503 = Problem & {
  code?: ConfirmImports503Code;
  until?: string;
};
