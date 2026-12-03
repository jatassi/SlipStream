import type { Problem } from "./problem.ts";
import type { SetTrackerGoal503Code } from "./setTrackerGoal503Code.ts";

export type SetTrackerGoal503 = Problem & {
  code?: SetTrackerGoal503Code;
  until?: string;
};
