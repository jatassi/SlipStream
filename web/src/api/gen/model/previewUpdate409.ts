import type { PreviewUpdate409Code } from "./previewUpdate409Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewUpdate409 = Problem & {
  code?: PreviewUpdate409Code;
};
