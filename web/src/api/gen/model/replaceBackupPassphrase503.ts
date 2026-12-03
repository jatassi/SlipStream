import type { Problem } from "./problem.ts";
import type { ReplaceBackupPassphrase503Code } from "./replaceBackupPassphrase503Code.ts";

export type ReplaceBackupPassphrase503 = Problem & {
  code?: ReplaceBackupPassphrase503Code;
  until?: string;
};
