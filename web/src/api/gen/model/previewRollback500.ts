import type { PreviewRollback500Code } from "./previewRollback500Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewRollback500 = Problem & {
  code?: PreviewRollback500Code;
};
