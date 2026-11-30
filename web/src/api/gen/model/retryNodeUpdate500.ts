import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate500Code } from "./retryNodeUpdate500Code.ts";

export type RetryNodeUpdate500 = Problem & {
  code?: RetryNodeUpdate500Code;
};
