import type { KeepSubtitleUpload503Code } from "./keepSubtitleUpload503Code.ts";
import type { Problem } from "./problem.ts";

export type KeepSubtitleUpload503 = Problem & {
  code?: KeepSubtitleUpload503Code;
  until?: string;
};
