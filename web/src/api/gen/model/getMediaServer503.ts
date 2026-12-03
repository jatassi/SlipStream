import type { GetMediaServer503Code } from "./getMediaServer503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMediaServer503 = Problem & {
  code?: GetMediaServer503Code;
  until?: string;
};
