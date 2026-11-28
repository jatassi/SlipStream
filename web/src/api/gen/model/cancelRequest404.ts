import type { CancelRequest404Code } from "./cancelRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest404 = Problem & {
  code?: CancelRequest404Code;
};
