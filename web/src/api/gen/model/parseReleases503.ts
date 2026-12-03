import type { ParseReleases503Code } from "./parseReleases503Code.ts";
import type { Problem } from "./problem.ts";

export type ParseReleases503 = Problem & {
  code?: ParseReleases503Code;
  until?: string;
};
