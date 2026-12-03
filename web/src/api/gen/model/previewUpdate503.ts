import type { PreviewUpdate503Code } from "./previewUpdate503Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewUpdate503 = Problem & {
  code?: PreviewUpdate503Code;
  until?: string;
};
