import type { InstallUpdate401Code } from "./installUpdate401Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate401 = Problem & {
  code?: InstallUpdate401Code;
};
