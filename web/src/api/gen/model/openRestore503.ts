import type { OpenRestore503Code } from "./openRestore503Code.ts";
import type { Problem } from "./problem.ts";

export type OpenRestore503 = Problem & {
  code?: OpenRestore503Code;
  until?: string;
};
