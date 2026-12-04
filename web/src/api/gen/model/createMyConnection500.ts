import type { CreateMyConnection500Code } from "./createMyConnection500Code.ts";
import type { Problem } from "./problem.ts";

export type CreateMyConnection500 = Problem & {
  code?: CreateMyConnection500Code;
};
