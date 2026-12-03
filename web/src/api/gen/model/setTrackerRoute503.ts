import type { Problem } from "./problem.ts";
import type { SetTrackerRoute503Code } from "./setTrackerRoute503Code.ts";

export type SetTrackerRoute503 = Problem & {
  code?: SetTrackerRoute503Code;
  until?: string;
};
