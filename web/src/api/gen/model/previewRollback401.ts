import type { PreviewRollback401Code } from "./previewRollback401Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewRollback401 = Problem & {
  code?: PreviewRollback401Code;
};
