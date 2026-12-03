import type { IgnoreSubtitleTrack503Code } from "./ignoreSubtitleTrack503Code.ts";
import type { Problem } from "./problem.ts";

export type IgnoreSubtitleTrack503 = Problem & {
  code?: IgnoreSubtitleTrack503Code;
  until?: string;
};
