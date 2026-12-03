import type { CancelHandover500Code } from "./cancelHandover500Code.ts";
import type { Problem } from "./problem.ts";

export type CancelHandover500 = Problem & {
  code?: CancelHandover500Code;
};
