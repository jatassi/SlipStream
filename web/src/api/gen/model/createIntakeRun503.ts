import type { CreateIntakeRun503Code } from "./createIntakeRun503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateIntakeRun503 = Problem & {
  code?: CreateIntakeRun503Code;
  until?: string;
};
