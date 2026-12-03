import type { Problem } from "./problem.ts";
import type { SetAddress503Code } from "./setAddress503Code.ts";

export type SetAddress503 = Problem & {
  code?: SetAddress503Code;
  until?: string;
};
