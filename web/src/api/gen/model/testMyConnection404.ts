import type { Problem } from "./problem.ts";
import type { TestMyConnection404Code } from "./testMyConnection404Code.ts";

export type TestMyConnection404 = Problem & {
  code?: TestMyConnection404Code;
};
