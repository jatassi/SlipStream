import type { ListBackups503Code } from "./listBackups503Code.ts";
import type { Problem } from "./problem.ts";

export type ListBackups503 = Problem & {
  code?: ListBackups503Code;
  until?: string;
};
