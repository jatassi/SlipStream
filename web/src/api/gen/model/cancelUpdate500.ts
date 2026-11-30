import type { CancelUpdate500Code } from "./cancelUpdate500Code.ts";
import type { Problem } from "./problem.ts";

export type CancelUpdate500 = Problem & {
  code?: CancelUpdate500Code;
};
