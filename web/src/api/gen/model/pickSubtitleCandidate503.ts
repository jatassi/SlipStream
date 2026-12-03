import type { PickSubtitleCandidate503Code } from "./pickSubtitleCandidate503Code.ts";
import type { Problem } from "./problem.ts";

export type PickSubtitleCandidate503 = Problem & {
  code?: PickSubtitleCandidate503Code;
  until?: string;
};
