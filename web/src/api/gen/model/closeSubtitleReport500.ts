import type { CloseSubtitleReport500Code } from "./closeSubtitleReport500Code.ts";
import type { Problem } from "./problem.ts";

export type CloseSubtitleReport500 = Problem & {
  code?: CloseSubtitleReport500Code;
};
