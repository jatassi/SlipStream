import type { Problem } from "./problem.ts";
import type { UpdateRequestSettings401Code } from "./updateRequestSettings401Code.ts";

export type UpdateRequestSettings401 = Problem & {
  code?: UpdateRequestSettings401Code;
};
