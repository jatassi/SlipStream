import type { AdjustFile404Code } from "./adjustFile404Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile404 = Problem & {
  code?: AdjustFile404Code;
};
