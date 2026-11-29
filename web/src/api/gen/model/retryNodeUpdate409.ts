import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate409Code } from "./retryNodeUpdate409Code.ts";

export type RetryNodeUpdate409 = Problem & {
  code?: RetryNodeUpdate409Code;
};
