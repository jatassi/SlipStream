import type { CheckForUpdates403Code } from "./checkForUpdates403Code.ts";
import type { Problem } from "./problem.ts";

export type CheckForUpdates403 = Problem & {
  code?: CheckForUpdates403Code;
};
