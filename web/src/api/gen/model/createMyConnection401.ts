import type { CreateMyConnection401Code } from "./createMyConnection401Code.ts";
import type { Problem } from "./problem.ts";

export type CreateMyConnection401 = Problem & {
  code?: CreateMyConnection401Code;
};
