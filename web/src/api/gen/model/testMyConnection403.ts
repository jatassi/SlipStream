import type { Problem } from "./problem.ts";
import type { TestMyConnection403Code } from "./testMyConnection403Code.ts";

export type TestMyConnection403 = Problem & {
  code?: TestMyConnection403Code;
};
