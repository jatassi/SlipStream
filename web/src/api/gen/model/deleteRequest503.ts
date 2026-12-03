import type { DeleteRequest503Code } from "./deleteRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequest503 = Problem & {
  code?: DeleteRequest503Code;
  until?: string;
};
