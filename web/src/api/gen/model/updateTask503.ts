import type { Problem } from "./problem.ts";
import type { UpdateTask503Code } from "./updateTask503Code.ts";

export type UpdateTask503 = Problem & {
  code?: UpdateTask503Code;
  until?: string;
};
