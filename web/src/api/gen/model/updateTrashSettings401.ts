import type { Problem } from "./problem.ts";
import type { UpdateTrashSettings401Code } from "./updateTrashSettings401Code.ts";

export type UpdateTrashSettings401 = Problem & {
  code?: UpdateTrashSettings401Code;
};
