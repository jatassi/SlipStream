import type { CheckBackupPassphrase503Code } from "./checkBackupPassphrase503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckBackupPassphrase503 = Problem & {
  code?: CheckBackupPassphrase503Code;
  until?: string;
};
