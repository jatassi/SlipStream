import type { CreateMyConnection422Code } from "./createMyConnection422Code.ts";
import type { Problem } from "./problem.ts";

export type CreateMyConnection422 = Problem & {
  code?: CreateMyConnection422Code;
  field?: string;
};
