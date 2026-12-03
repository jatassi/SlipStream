import type { GetSubtitleSettings503Code } from "./getSubtitleSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSubtitleSettings503 = Problem & {
  code?: GetSubtitleSettings503Code;
  until?: string;
};
