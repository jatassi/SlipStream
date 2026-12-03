import type { ClaimWorker503Code } from "./claimWorker503Code.ts";
import type { Problem } from "./problem.ts";

export type ClaimWorker503 = Problem & {
  code?: ClaimWorker503Code;
  until?: string;
};
