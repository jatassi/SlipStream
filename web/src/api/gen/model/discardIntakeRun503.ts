import type { DiscardIntakeRun503Code } from "./discardIntakeRun503Code.ts";
import type { Problem } from "./problem.ts";

export type DiscardIntakeRun503 = Problem & {
  code?: DiscardIntakeRun503Code;
  until?: string;
};
