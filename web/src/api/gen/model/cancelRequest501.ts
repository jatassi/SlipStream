import type { CancelRequest501Code } from "./cancelRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest501 = Problem & {
  code?: CancelRequest501Code;
};
