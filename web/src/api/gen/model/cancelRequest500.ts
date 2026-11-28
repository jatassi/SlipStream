import type { CancelRequest500Code } from "./cancelRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest500 = Problem & {
  code?: CancelRequest500Code;
};
