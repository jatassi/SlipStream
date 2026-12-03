import type { Problem } from "./problem.ts";
import type { UploadSubtitle503Code } from "./uploadSubtitle503Code.ts";

export type UploadSubtitle503 = Problem & {
  code?: UploadSubtitle503Code;
  until?: string;
};
