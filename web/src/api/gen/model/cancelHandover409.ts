import type { CancelHandover409Code } from "./cancelHandover409Code.ts";
import type { Problem } from "./problem.ts";

export type CancelHandover409 = Problem & {
  code?: CancelHandover409Code;
};
