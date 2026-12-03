import type { ListOpenTaskRuns503Code } from "./listOpenTaskRuns503Code.ts";
import type { Problem } from "./problem.ts";

export type ListOpenTaskRuns503 = Problem & {
  code?: ListOpenTaskRuns503Code;
  until?: string;
};
