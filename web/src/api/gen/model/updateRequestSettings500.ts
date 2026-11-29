import type { Problem } from "./problem.ts";
import type { UpdateRequestSettings500Code } from "./updateRequestSettings500Code.ts";

export type UpdateRequestSettings500 = Problem & {
  code?: UpdateRequestSettings500Code;
};
