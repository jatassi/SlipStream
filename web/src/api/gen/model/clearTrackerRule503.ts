import type { ClearTrackerRule503Code } from "./clearTrackerRule503Code.ts";
import type { Problem } from "./problem.ts";

export type ClearTrackerRule503 = Problem & {
  code?: ClearTrackerRule503Code;
  until?: string;
};
