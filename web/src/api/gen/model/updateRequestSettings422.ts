import type { Problem } from "./problem.ts";
import type { UpdateRequestSettings422Code } from "./updateRequestSettings422Code.ts";

export type UpdateRequestSettings422 = Problem & {
  code?: UpdateRequestSettings422Code;
};
