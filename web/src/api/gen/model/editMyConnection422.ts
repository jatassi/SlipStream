import type { EditMyConnection422Code } from "./editMyConnection422Code.ts";
import type { Problem } from "./problem.ts";

export type EditMyConnection422 = Problem & {
  code?: EditMyConnection422Code;
  field?: string;
};
