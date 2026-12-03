import type { Problem } from "./problem.ts";
import type { StartSubtitleCandidates503Code } from "./startSubtitleCandidates503Code.ts";

export type StartSubtitleCandidates503 = Problem & {
  code?: StartSubtitleCandidates503Code;
  until?: string;
};
