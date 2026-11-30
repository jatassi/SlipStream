import type { CheckForUpdates500Code } from "./checkForUpdates500Code.ts";
import type { Problem } from "./problem.ts";

export type CheckForUpdates500 = Problem & {
  code?: CheckForUpdates500Code;
};
