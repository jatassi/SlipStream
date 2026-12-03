import type { AbandonHandover422Code } from "./abandonHandover422Code.ts";
import type { Problem } from "./problem.ts";

export type AbandonHandover422 = Problem & {
  code?: AbandonHandover422Code;
};
