import type { InstallUpdate409Code } from "./installUpdate409Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate409 = Problem & {
  code?: InstallUpdate409Code;
};
