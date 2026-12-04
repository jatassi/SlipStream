import type { EditMyConnection500Code } from "./editMyConnection500Code.ts";
import type { Problem } from "./problem.ts";

export type EditMyConnection500 = Problem & {
  code?: EditMyConnection500Code;
};
