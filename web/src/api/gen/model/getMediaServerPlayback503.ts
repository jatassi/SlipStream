import type { GetMediaServerPlayback503Code } from "./getMediaServerPlayback503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMediaServerPlayback503 = Problem & {
  code?: GetMediaServerPlayback503Code;
  until?: string;
};
