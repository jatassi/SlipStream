import type { GetTracker503Code } from "./getTracker503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTracker503 = Problem & {
  code?: GetTracker503Code;
  until?: string;
};
