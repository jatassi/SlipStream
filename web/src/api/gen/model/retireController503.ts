import type { Problem } from "./problem.ts";
import type { RetireController503Code } from "./retireController503Code.ts";

export type RetireController503 = Problem & {
  code?: RetireController503Code;
  until?: string;
};
