import type { ActOnTorrents503Code } from "./actOnTorrents503Code.ts";
import type { Problem } from "./problem.ts";

export type ActOnTorrents503 = Problem & {
  code?: ActOnTorrents503Code;
  until?: string;
};
