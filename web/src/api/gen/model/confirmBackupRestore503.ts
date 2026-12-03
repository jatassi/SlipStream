import type { ConfirmBackupRestore503Code } from "./confirmBackupRestore503Code.ts";
import type { Problem } from "./problem.ts";

export type ConfirmBackupRestore503 = Problem & {
  code?: ConfirmBackupRestore503Code;
  until?: string;
};
