import type { CloseSubtitleReport503Code } from "./closeSubtitleReport503Code.ts";
import type { Problem } from "./problem.ts";

export type CloseSubtitleReport503 = Problem & {
  code?: CloseSubtitleReport503Code;
  until?: string;
};
