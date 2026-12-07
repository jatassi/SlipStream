import type { CreateResetLinks503Code } from "./createResetLinks503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateResetLinks503 = Problem & {
  code?: CreateResetLinks503Code;
  until?: string;
};
