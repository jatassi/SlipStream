import type { Problem } from "./problem.ts";
import type { RetryConversion503Code } from "./retryConversion503Code.ts";

export type RetryConversion503 = Problem & {
  code?: RetryConversion503Code;
  until?: string;
};
