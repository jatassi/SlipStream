import type { AdjustFile401Code } from "./adjustFile401Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile401 = Problem & {
  code?: AdjustFile401Code;
};
