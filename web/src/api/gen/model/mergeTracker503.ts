import type { MergeTracker503Code } from "./mergeTracker503Code.ts";
import type { Problem } from "./problem.ts";

export type MergeTracker503 = Problem & {
  code?: MergeTracker503Code;
  until?: string;
};
