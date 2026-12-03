import type { ListTrackerRoutes503Code } from "./listTrackerRoutes503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTrackerRoutes503 = Problem & {
  code?: ListTrackerRoutes503Code;
  until?: string;
};
