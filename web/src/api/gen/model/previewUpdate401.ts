import type { PreviewUpdate401Code } from "./previewUpdate401Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewUpdate401 = Problem & {
  code?: PreviewUpdate401Code;
};
