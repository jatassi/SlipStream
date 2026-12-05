import type { AdjustFile409Code } from "./adjustFile409Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile409 = Problem & {
  code?: AdjustFile409Code;
};
