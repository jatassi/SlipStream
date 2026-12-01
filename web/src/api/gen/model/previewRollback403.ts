import type { PreviewRollback403Code } from "./previewRollback403Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewRollback403 = Problem & {
  code?: PreviewRollback403Code;
};
