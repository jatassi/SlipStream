import type { Problem } from "./problem.ts";
import type { StageBackupRestore503Code } from "./stageBackupRestore503Code.ts";

export type StageBackupRestore503 = Problem & {
  code?: StageBackupRestore503Code;
  until?: string;
};
