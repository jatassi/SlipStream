import type { GetMoveSettings503Code } from "./getMoveSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMoveSettings503 = Problem & {
  code?: GetMoveSettings503Code;
  until?: string;
};
