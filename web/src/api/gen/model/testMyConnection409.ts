import type { Problem } from "./problem.ts";
import type { TestMyConnection409Code } from "./testMyConnection409Code.ts";

export type TestMyConnection409 = Problem & {
  code?: TestMyConnection409Code;
};
