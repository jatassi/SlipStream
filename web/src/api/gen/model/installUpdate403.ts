import type { InstallUpdate403Code } from "./installUpdate403Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate403 = Problem & {
  code?: InstallUpdate403Code;
};
