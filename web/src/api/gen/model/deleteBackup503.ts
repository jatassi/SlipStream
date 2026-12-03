import type { DeleteBackup503Code } from "./deleteBackup503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteBackup503 = Problem & {
  code?: DeleteBackup503Code;
  until?: string;
};
