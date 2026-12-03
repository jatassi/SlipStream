import type { CheckForUpdates503Code } from "./checkForUpdates503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckForUpdates503 = Problem & {
  code?: CheckForUpdates503Code;
  until?: string;
};
