import type { InstallUpdate503Code } from "./installUpdate503Code.ts";
import type { Problem } from "./problem.ts";

export type InstallUpdate503 = Problem & {
  code?: InstallUpdate503Code;
  until?: string;
};
