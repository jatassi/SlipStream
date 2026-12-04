import type { Problem } from "./problem.ts";
import type { UpdateTrashSettings500Code } from "./updateTrashSettings500Code.ts";

export type UpdateTrashSettings500 = Problem & {
  code?: UpdateTrashSettings500Code;
};
