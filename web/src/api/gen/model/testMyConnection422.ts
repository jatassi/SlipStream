import type { Problem } from "./problem.ts";
import type { TestMyConnection422Code } from "./testMyConnection422Code.ts";

export type TestMyConnection422 = Problem & {
  code?: TestMyConnection422Code;
  field?: string;
};
