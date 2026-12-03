import type { GetBackupPassphrase503Code } from "./getBackupPassphrase503Code.ts";
import type { Problem } from "./problem.ts";

export type GetBackupPassphrase503 = Problem & {
  code?: GetBackupPassphrase503Code;
  until?: string;
};
