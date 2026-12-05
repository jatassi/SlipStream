import type { Problem } from "./problem.ts";
import type { TestMyConnection500Code } from "./testMyConnection500Code.ts";

export type TestMyConnection500 = Problem & {
  code?: TestMyConnection500Code;
};
