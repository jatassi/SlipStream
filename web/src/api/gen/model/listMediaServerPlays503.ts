import type { ListMediaServerPlays503Code } from "./listMediaServerPlays503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerPlays503 = Problem & {
  code?: ListMediaServerPlays503Code;
  until?: string;
};
