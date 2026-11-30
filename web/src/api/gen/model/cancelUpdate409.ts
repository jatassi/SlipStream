import type { CancelUpdate409Code } from "./cancelUpdate409Code.ts";
import type { Problem } from "./problem.ts";

export type CancelUpdate409 = Problem & {
  code?: CancelUpdate409Code;
};
