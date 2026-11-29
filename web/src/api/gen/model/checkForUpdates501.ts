import type { CheckForUpdates501Code } from "./checkForUpdates501Code.ts";
import type { Problem } from "./problem.ts";

export type CheckForUpdates501 = Problem & {
  code?: CheckForUpdates501Code;
};
