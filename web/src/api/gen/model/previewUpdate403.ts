import type { PreviewUpdate403Code } from "./previewUpdate403Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewUpdate403 = Problem & {
  code?: PreviewUpdate403Code;
};
