import type { GetSystemHealth503Code } from "./getSystemHealth503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSystemHealth503 = Problem & {
  code?: GetSystemHealth503Code;
  until?: string;
};
