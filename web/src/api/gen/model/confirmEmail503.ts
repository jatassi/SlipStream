import type { ConfirmEmail503Code } from "./confirmEmail503Code.ts";
import type { Problem } from "./problem.ts";

export type ConfirmEmail503 = Problem & {
  code?: ConfirmEmail503Code;
  until?: string;
};
