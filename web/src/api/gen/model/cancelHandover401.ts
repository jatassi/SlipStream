import type { CancelHandover401Code } from "./cancelHandover401Code.ts";
import type { Problem } from "./problem.ts";

export type CancelHandover401 = Problem & {
  code?: CancelHandover401Code;
};
