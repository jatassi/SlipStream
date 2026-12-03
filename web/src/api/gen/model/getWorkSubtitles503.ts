import type { GetWorkSubtitles503Code } from "./getWorkSubtitles503Code.ts";
import type { Problem } from "./problem.ts";

export type GetWorkSubtitles503 = Problem & {
  code?: GetWorkSubtitles503Code;
  until?: string;
};
