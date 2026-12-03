import type { AddBackupDestination503Code } from "./addBackupDestination503Code.ts";
import type { Problem } from "./problem.ts";

export type AddBackupDestination503 = Problem & {
  code?: AddBackupDestination503Code;
  until?: string;
};
