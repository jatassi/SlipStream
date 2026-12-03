import type { MarkRootGone503Code } from "./markRootGone503Code.ts";
import type { Problem } from "./problem.ts";

export type MarkRootGone503 = Problem & {
  code?: MarkRootGone503Code;
  until?: string;
};
