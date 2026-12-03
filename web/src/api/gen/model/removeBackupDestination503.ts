import type { Problem } from "./problem.ts";
import type { RemoveBackupDestination503Code } from "./removeBackupDestination503Code.ts";

export type RemoveBackupDestination503 = Problem & {
  code?: RemoveBackupDestination503Code;
  until?: string;
};
