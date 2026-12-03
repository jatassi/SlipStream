import type { Problem } from "./problem.ts";
import type { RetryNodeUpdate503Code } from "./retryNodeUpdate503Code.ts";

export type RetryNodeUpdate503 = Problem & {
  code?: RetryNodeUpdate503Code;
  until?: string;
};
