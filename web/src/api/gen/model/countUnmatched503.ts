import type { CountUnmatched503Code } from "./countUnmatched503Code.ts";
import type { Problem } from "./problem.ts";

export type CountUnmatched503 = Problem & {
  code?: CountUnmatched503Code;
  until?: string;
};
