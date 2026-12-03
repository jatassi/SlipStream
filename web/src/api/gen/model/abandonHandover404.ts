import type { AbandonHandover404Code } from "./abandonHandover404Code.ts";
import type { Problem } from "./problem.ts";

export type AbandonHandover404 = Problem & {
  code?: AbandonHandover404Code;
};
