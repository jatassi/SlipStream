import type { EditMyConnection503Code } from "./editMyConnection503Code.ts";
import type { Problem } from "./problem.ts";

export type EditMyConnection503 = Problem & {
  code?: EditMyConnection503Code;
  until?: string;
};
