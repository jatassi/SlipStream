import type { PreviewCatalogRecord503Code } from "./previewCatalogRecord503Code.ts";
import type { Problem } from "./problem.ts";

export type PreviewCatalogRecord503 = Problem & {
  code?: PreviewCatalogRecord503Code;
  until?: string;
};
