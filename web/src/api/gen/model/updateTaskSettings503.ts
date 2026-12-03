import type { Problem } from "./problem.ts";
import type { UpdateTaskSettings503Code } from "./updateTaskSettings503Code.ts";

export type UpdateTaskSettings503 = Problem & {
  code?: UpdateTaskSettings503Code;
  until?: string;
};
