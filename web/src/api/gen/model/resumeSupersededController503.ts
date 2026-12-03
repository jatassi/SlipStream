import type { Problem } from "./problem.ts";
import type { ResumeSupersededController503Code } from "./resumeSupersededController503Code.ts";

export type ResumeSupersededController503 = Problem & {
  code?: ResumeSupersededController503Code;
  until?: string;
};
