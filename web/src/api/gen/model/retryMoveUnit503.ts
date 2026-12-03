import type { Problem } from "./problem.ts";
import type { RetryMoveUnit503Code } from "./retryMoveUnit503Code.ts";

export type RetryMoveUnit503 = Problem & {
  code?: RetryMoveUnit503Code;
  until?: string;
};
