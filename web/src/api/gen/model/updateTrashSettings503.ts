import type { Problem } from "./problem.ts";
import type { UpdateTrashSettings503Code } from "./updateTrashSettings503Code.ts";

export type UpdateTrashSettings503 = Problem & {
  code?: UpdateTrashSettings503Code;
  until?: string;
};
