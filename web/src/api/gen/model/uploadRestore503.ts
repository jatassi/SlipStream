import type { Problem } from "./problem.ts";
import type { UploadRestore503Code } from "./uploadRestore503Code.ts";

export type UploadRestore503 = Problem & {
  code?: UploadRestore503Code;
  until?: string;
};
