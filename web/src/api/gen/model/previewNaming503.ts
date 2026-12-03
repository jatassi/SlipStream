import type { PreviewNaming503Code } from "./previewNaming503Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewNaming503 = Problem & {
  code?: PreviewNaming503Code;
  until?: string;
};
