import type { GetTorrent503Code } from "./getTorrent503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTorrent503 = Problem & {
  code?: GetTorrent503Code;
  until?: string;
};
