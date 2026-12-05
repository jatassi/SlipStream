import type { AdjustFile403Code } from "./adjustFile403Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile403 = Problem & {
  code?: AdjustFile403Code;
};
