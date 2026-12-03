import type { Problem } from "./problem.ts";
import type { SetFirstRunStep503Code } from "./setFirstRunStep503Code.ts";

export type SetFirstRunStep503 = Problem & {
  code?: SetFirstRunStep503Code;
  until?: string;
};
