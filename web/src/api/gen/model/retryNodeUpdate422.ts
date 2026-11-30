import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate422Code } from "./retryNodeUpdate422Code.ts";

export type RetryNodeUpdate422 = Problem & {
  code?: RetryNodeUpdate422Code;
};
