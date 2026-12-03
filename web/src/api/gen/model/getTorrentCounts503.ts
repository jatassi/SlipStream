import type { GetTorrentCounts503Code } from "./getTorrentCounts503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTorrentCounts503 = Problem & {
  code?: GetTorrentCounts503Code;
  until?: string;
};
