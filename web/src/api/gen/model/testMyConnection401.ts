import type { Problem } from "./problem.ts";
import type { TestMyConnection401Code } from "./testMyConnection401Code.ts";

export type TestMyConnection401 = Problem & {
  code?: TestMyConnection401Code;
};
