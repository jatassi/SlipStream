import type { Problem } from "./problem.ts";
import type { SaveBackupPassphrase503Code } from "./saveBackupPassphrase503Code.ts";

export type SaveBackupPassphrase503 = Problem & {
  code?: SaveBackupPassphrase503Code;
  until?: string;
};
