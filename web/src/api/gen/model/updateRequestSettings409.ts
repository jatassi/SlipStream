import type { Problem } from "./problem.ts";
import type { UpdateRequestSettings409Code } from "./updateRequestSettings409Code.ts";

export type UpdateRequestSettings409 = Problem & {
  code?: UpdateRequestSettings409Code;
};
