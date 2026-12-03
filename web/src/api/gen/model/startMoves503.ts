import type { Problem } from "./problem.ts";
import type { StartMoves503Code } from "./startMoves503Code.ts";

export type StartMoves503 = Problem & {
  code?: StartMoves503Code;
  until?: string;
};
