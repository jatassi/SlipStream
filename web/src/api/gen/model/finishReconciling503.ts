import type { FinishReconciling503Code } from "./finishReconciling503Code.ts";
import type { Problem } from "./problem.ts";

export type FinishReconciling503 = Problem & {
  code?: FinishReconciling503Code;
  until?: string;
};
