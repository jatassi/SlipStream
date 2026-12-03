import type { CancelMoves503Code } from "./cancelMoves503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelMoves503 = Problem & {
  code?: CancelMoves503Code;
  until?: string;
};
