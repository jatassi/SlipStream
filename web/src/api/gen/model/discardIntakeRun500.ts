import type { DiscardIntakeRun500Code } from "./discardIntakeRun500Code.ts";
import type { Problem } from "./problem.ts";

export type DiscardIntakeRun500 = Problem & {
  code?: DiscardIntakeRun500Code;
};
