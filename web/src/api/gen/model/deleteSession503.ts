import type { DeleteSession503Code } from "./deleteSession503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteSession503 = Problem & {
  code?: DeleteSession503Code;
  until?: string;
};
