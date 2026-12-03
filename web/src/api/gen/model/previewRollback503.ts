import type { PreviewRollback503Code } from "./previewRollback503Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewRollback503 = Problem & {
  code?: PreviewRollback503Code;
  until?: string;
};
