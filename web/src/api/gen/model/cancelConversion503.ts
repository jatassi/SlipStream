import type { CancelConversion503Code } from "./cancelConversion503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelConversion503 = Problem & {
  code?: CancelConversion503Code;
  until?: string;
};
