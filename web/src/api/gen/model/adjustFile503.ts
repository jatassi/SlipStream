import type { AdjustFile503Code } from "./adjustFile503Code.ts";
import type { Problem } from "./problem.ts";

export type AdjustFile503 = Problem & {
  code?: AdjustFile503Code;
  until?: string;
};
