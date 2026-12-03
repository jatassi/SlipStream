import type { CancelRequest503Code } from "./cancelRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest503 = Problem & {
  code?: CancelRequest503Code;
  until?: string;
};
