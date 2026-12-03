import type { ConfirmRestore503Code } from "./confirmRestore503Code.ts";
import type { Problem } from "./problem.ts";

export type ConfirmRestore503 = Problem & {
  code?: ConfirmRestore503Code;
  until?: string;
};
