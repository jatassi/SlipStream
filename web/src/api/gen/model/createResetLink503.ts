import type { CreateResetLink503Code } from "./createResetLink503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateResetLink503 = Problem & {
  code?: CreateResetLink503Code;
  until?: string;
};
