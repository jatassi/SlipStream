import type { InstallUpdate422Code } from "./installUpdate422Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate422 = Problem & {
  code?: InstallUpdate422Code;
};
