import type { CheckForUpdates409Code } from "./checkForUpdates409Code.ts";
import type { Problem } from "./problem.ts";

export type CheckForUpdates409 = Problem & {
  code?: CheckForUpdates409Code;
};
