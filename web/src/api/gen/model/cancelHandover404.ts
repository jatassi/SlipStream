import type { CancelHandover404Code } from "./cancelHandover404Code.ts";
import type { Problem } from "./problem.ts";

export type CancelHandover404 = Problem & {
  code?: CancelHandover404Code;
};
