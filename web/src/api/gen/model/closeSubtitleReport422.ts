import type { CloseSubtitleReport422Code } from "./closeSubtitleReport422Code.ts";
import type { Problem } from "./problem.ts";

export type CloseSubtitleReport422 = Problem & {
  code?: CloseSubtitleReport422Code;
};
