import type { GetSubtitleAttempt503Code } from "./getSubtitleAttempt503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSubtitleAttempt503 = Problem & {
  code?: GetSubtitleAttempt503Code;
  until?: string;
};
