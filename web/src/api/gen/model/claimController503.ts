import type { ClaimController503Code } from "./claimController503Code.ts";
import type { Problem } from "./problem.ts";

export type ClaimController503 = Problem & {
  code?: ClaimController503Code;
  until?: string;
};
