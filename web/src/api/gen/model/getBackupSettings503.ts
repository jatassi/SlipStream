import type { GetBackupSettings503Code } from "./getBackupSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetBackupSettings503 = Problem & {
  code?: GetBackupSettings503Code;
  until?: string;
};
