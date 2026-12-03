import type { Problem } from "./problem.ts";
import type { UpdateSubtitleSettings503Code } from "./updateSubtitleSettings503Code.ts";

export type UpdateSubtitleSettings503 = Problem & {
  code?: UpdateSubtitleSettings503Code;
  until?: string;
};
