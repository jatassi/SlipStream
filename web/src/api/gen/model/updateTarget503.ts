import type { Problem } from "./problem.ts";
import type { UpdateTarget503Code } from "./updateTarget503Code.ts";

export type UpdateTarget503 = Problem & {
  code?: UpdateTarget503Code;
  until?: string;
};
