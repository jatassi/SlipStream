import type { Problem } from "./problem.ts";
import type { SetNodeDial503Code } from "./setNodeDial503Code.ts";

export type SetNodeDial503 = Problem & {
  code?: SetNodeDial503Code;
  until?: string;
};
