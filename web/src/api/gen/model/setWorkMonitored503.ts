import type { Problem } from "./problem.ts";
import type { SetWorkMonitored503Code } from "./setWorkMonitored503Code.ts";

export type SetWorkMonitored503 = Problem & {
  code?: SetWorkMonitored503Code;
  until?: string;
};
