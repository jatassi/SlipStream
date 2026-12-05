import type { CreateMyConnection503Code } from "./createMyConnection503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateMyConnection503 = Problem & {
  code?: CreateMyConnection503Code;
  until?: string;
};
