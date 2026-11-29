import type { Problem } from "./problem.ts";
import type { UpdateRequestSettings403Code } from "./updateRequestSettings403Code.ts";

export type UpdateRequestSettings403 = Problem & {
  code?: UpdateRequestSettings403Code;
};
