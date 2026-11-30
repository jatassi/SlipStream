import type { CheckForUpdates401Code } from "./checkForUpdates401Code.ts";
import type { Problem } from "./problem.ts";

export type CheckForUpdates401 = Problem & {
  code?: CheckForUpdates401Code;
};
