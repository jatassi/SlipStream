import type { Problem } from "./problem.ts";
import type { TestMyConnection503Code } from "./testMyConnection503Code.ts";

export type TestMyConnection503 = Problem & {
  code?: TestMyConnection503Code;
  until?: string;
};
