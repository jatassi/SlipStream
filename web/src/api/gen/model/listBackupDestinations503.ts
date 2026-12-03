import type { ListBackupDestinations503Code } from "./listBackupDestinations503Code.ts";
import type { Problem } from "./problem.ts";

export type ListBackupDestinations503 = Problem & {
  code?: ListBackupDestinations503Code;
  until?: string;
};
