import type { EditMyConnection401Code } from "./editMyConnection401Code.ts";
import type { Problem } from "./problem.ts";

export type EditMyConnection401 = Problem & {
  code?: EditMyConnection401Code;
};
