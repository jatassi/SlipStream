import type { Problem } from "./problem.ts";
import type { StopSupersededController503Code } from "./stopSupersededController503Code.ts";

export type StopSupersededController503 = Problem & {
  code?: StopSupersededController503Code;
  until?: string;
};
