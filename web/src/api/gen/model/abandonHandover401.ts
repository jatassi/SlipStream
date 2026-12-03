import type { AbandonHandover401Code } from "./abandonHandover401Code.ts";
import type { Problem } from "./problem.ts";

export type AbandonHandover401 = Problem & {
  code?: AbandonHandover401Code;
};
