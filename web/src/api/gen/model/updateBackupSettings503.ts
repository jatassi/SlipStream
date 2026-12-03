import type { Problem } from "./problem.ts";
import type { UpdateBackupSettings503Code } from "./updateBackupSettings503Code.ts";

export type UpdateBackupSettings503 = Problem & {
  code?: UpdateBackupSettings503Code;
  until?: string;
};
