import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate401Code } from "./retryNodeUpdate401Code.ts";

export type RetryNodeUpdate401 = Problem & {
  code?: RetryNodeUpdate401Code;
};
