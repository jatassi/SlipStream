import type { AbandonHandover500Code } from "./abandonHandover500Code.ts";
import type { Problem } from "./problem.ts";

export type AbandonHandover500 = Problem & {
  code?: AbandonHandover500Code;
};
