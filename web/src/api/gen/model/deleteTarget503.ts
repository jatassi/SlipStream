import type { DeleteTarget503Code } from "./deleteTarget503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteTarget503 = Problem & {
  code?: DeleteTarget503Code;
  until?: string;
};
