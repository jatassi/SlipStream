import type { GetMediaServerSettings503Code } from "./getMediaServerSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMediaServerSettings503 = Problem & {
  code?: GetMediaServerSettings503Code;
  until?: string;
};
