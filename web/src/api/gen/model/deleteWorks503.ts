import type { DeleteWorks503Code } from "./deleteWorks503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteWorks503 = Problem & {
  code?: DeleteWorks503Code;
  until?: string;
};
