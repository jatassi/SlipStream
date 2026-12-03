import type { GetDefaultGoal503Code } from "./getDefaultGoal503Code.ts";
import type { Problem } from "./problem.ts";

export type GetDefaultGoal503 = Problem & {
  code?: GetDefaultGoal503Code;
  until?: string;
};
