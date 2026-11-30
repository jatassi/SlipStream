import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate403Code } from "./retryNodeUpdate403Code.ts";

export type RetryNodeUpdate403 = Problem & {
  code?: RetryNodeUpdate403Code;
};
