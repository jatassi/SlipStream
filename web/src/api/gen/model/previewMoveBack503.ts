import type { PreviewMoveBack503Code } from "./previewMoveBack503Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewMoveBack503 = Problem & {
  code?: PreviewMoveBack503Code;
  until?: string;
};
