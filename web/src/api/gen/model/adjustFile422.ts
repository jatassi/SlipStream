import type { AdjustFile422Code } from "./adjustFile422Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile422 = Problem & {
  code?: AdjustFile422Code;
};
