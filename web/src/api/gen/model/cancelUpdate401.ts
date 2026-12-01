import type { CancelUpdate401Code } from "./cancelUpdate401Code.ts";
import type { Problem } from "./problem.ts";

export type CancelUpdate401 = Problem & {
  code?: CancelUpdate401Code;
};
