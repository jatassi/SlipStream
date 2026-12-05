import type { AdjustFile500Code } from "./adjustFile500Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile500 = Problem & {
  code?: AdjustFile500Code;
};
