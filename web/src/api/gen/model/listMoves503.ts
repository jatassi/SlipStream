import type { ListMoves503Code } from "./listMoves503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMoves503 = Problem & {
  code?: ListMoves503Code;
  until?: string;
};
