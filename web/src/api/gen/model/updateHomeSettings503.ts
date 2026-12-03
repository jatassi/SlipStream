import type { Problem } from "./problem.ts";
import type { UpdateHomeSettings503Code } from "./updateHomeSettings503Code.ts";

export type UpdateHomeSettings503 = Problem & {
  code?: UpdateHomeSettings503Code;
  until?: string;
};
