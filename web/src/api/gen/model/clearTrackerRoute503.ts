import type { ClearTrackerRoute503Code } from "./clearTrackerRoute503Code.ts";
import type { Problem } from "./problem.ts";

export type ClearTrackerRoute503 = Problem & {
  code?: ClearTrackerRoute503Code;
  until?: string;
};
