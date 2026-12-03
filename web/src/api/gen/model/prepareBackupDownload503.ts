import type { PrepareBackupDownload503Code } from "./prepareBackupDownload503Code.ts";
import type { Problem } from "./problem.ts";

export type PrepareBackupDownload503 = Problem & {
  code?: PrepareBackupDownload503Code;
  until?: string;
};
