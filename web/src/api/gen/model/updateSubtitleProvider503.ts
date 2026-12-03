import type { Problem } from "./problem.ts";
import type { UpdateSubtitleProvider503Code } from "./updateSubtitleProvider503Code.ts";

export type UpdateSubtitleProvider503 = Problem & {
  code?: UpdateSubtitleProvider503Code;
  until?: string;
};
