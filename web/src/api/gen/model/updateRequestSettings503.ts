import type { Problem } from "./problem.ts";
import type { UpdateRequestSettings503Code } from "./updateRequestSettings503Code.ts";

export type UpdateRequestSettings503 = Problem & {
  code?: UpdateRequestSettings503Code;
  until?: string;
};
