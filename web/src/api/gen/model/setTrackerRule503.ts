import type { Problem } from "./problem.ts";
import type { SetTrackerRule503Code } from "./setTrackerRule503Code.ts";

export type SetTrackerRule503 = Problem & {
  code?: SetTrackerRule503Code;
  until?: string;
};
