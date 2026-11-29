import type { InstallUpdate501Code } from "./installUpdate501Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate501 = Problem & {
  code?: InstallUpdate501Code;
};
