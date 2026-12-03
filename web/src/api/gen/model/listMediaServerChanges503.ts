import type { ListMediaServerChanges503Code } from "./listMediaServerChanges503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerChanges503 = Problem & {
  code?: ListMediaServerChanges503Code;
  until?: string;
};
