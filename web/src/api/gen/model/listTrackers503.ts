import type { ListTrackers503Code } from "./listTrackers503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTrackers503 = Problem & {
  code?: ListTrackers503Code;
  until?: string;
};
