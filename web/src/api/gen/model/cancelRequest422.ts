import type { CancelRequest422Code } from "./cancelRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest422 = Problem & {
  code?: CancelRequest422Code;
};
