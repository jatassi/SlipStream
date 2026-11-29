import type { CancelRequest409Code } from "./cancelRequest409Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest409 = Problem & {
  code?: CancelRequest409Code;
  decision?: string;
};
