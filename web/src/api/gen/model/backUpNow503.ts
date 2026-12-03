import type { BackUpNow503Code } from "./backUpNow503Code.ts";
import type { Problem } from "./problem.ts";

export type BackUpNow503 = Problem & {
  code?: BackUpNow503Code;
  until?: string;
};
