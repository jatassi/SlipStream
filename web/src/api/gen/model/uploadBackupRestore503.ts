import type { Problem } from "./problem.ts";
import type { UploadBackupRestore503Code } from "./uploadBackupRestore503Code.ts";

export type UploadBackupRestore503 = Problem & {
  code?: UploadBackupRestore503Code;
  until?: string;
};
