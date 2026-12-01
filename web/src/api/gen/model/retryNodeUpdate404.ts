import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate404Code } from "./retryNodeUpdate404Code.ts";

export type RetryNodeUpdate404 = Problem & {
  code?: RetryNodeUpdate404Code;
};
