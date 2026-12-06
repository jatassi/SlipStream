import type { CloseSubtitleReport404Code } from "./closeSubtitleReport404Code.ts";
import type { Problem } from "./problem.ts";

export type CloseSubtitleReport404 = Problem & {
  code?: CloseSubtitleReport404Code;
};
