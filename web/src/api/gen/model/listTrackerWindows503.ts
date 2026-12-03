import type { ListTrackerWindows503Code } from "./listTrackerWindows503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTrackerWindows503 = Problem & {
  code?: ListTrackerWindows503Code;
  until?: string;
};
