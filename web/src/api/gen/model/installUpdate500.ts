import type { InstallUpdate500Code } from "./installUpdate500Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate500 = Problem & {
  code?: InstallUpdate500Code;
};
