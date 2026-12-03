import type { Problem } from "./problem.ts";
import type { PullBackup503Code } from "./pullBackup503Code.ts";

export type PullBackup503 = Problem & {
  code?: PullBackup503Code;
  until?: string;
};
