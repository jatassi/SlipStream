import type { OpenBackupRestore503Code } from "./openBackupRestore503Code.ts";
import type { Problem } from "./problem.ts";

export type OpenBackupRestore503 = Problem & {
  code?: OpenBackupRestore503Code;
  until?: string;
};
