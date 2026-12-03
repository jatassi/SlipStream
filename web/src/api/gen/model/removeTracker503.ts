import type { Problem } from "./problem.ts";
import type { RemoveTracker503Code } from "./removeTracker503Code.ts";

export type RemoveTracker503 = Problem & {
  code?: RemoveTracker503Code;
  until?: string;
};
