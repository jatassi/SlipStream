import type { DeleteMyConnection503Code } from "./deleteMyConnection503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteMyConnection503 = Problem & {
  code?: DeleteMyConnection503Code;
  until?: string;
};
