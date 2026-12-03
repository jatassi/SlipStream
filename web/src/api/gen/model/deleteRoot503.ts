import type { DeleteRoot503Code } from "./deleteRoot503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRoot503 = Problem & {
  code?: DeleteRoot503Code;
  until?: string;
};
