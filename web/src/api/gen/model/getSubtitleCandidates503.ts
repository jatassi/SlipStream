import type { GetSubtitleCandidates503Code } from "./getSubtitleCandidates503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSubtitleCandidates503 = Problem & {
  code?: GetSubtitleCandidates503Code;
  until?: string;
};
