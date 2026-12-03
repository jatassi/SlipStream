import type { PatchMoveSettings503Code } from "./patchMoveSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type PatchMoveSettings503 = Problem & {
  code?: PatchMoveSettings503Code;
  until?: string;
};
