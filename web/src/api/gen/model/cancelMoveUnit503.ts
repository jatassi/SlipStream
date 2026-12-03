import type { CancelMoveUnit503Code } from "./cancelMoveUnit503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelMoveUnit503 = Problem & {
  code?: CancelMoveUnit503Code;
  until?: string;
};
