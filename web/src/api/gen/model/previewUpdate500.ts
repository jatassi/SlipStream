import type { PreviewUpdate500Code } from "./previewUpdate500Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewUpdate500 = Problem & {
  code?: PreviewUpdate500Code;
};
