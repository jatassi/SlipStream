import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks503Code } from "./sendIntakeResetLinks503Code.ts";

export type SendIntakeResetLinks503 = Problem & {
  code?: SendIntakeResetLinks503Code;
  until?: string;
};
