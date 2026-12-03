import type { Problem } from "./problem.ts";
import type { SetDefaultGoal503Code } from "./setDefaultGoal503Code.ts";

export type SetDefaultGoal503 = Problem & {
  code?: SetDefaultGoal503Code;
  until?: string;
};
