import type { AbandonHandover409Code } from "./abandonHandover409Code.ts";
import type { Problem } from "./problem.ts";

export type AbandonHandover409 = Problem & {
  code?: AbandonHandover409Code;
};
