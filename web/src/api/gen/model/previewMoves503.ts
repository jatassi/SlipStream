import type { PreviewMoves503Code } from "./previewMoves503Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewMoves503 = Problem & {
  code?: PreviewMoves503Code;
  until?: string;
};
