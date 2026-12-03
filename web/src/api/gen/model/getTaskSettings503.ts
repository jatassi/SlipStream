import type { GetTaskSettings503Code } from "./getTaskSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTaskSettings503 = Problem & {
  code?: GetTaskSettings503Code;
  until?: string;
};
