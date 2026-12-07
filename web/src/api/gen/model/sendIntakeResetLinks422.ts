import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks422Code } from "./sendIntakeResetLinks422Code.ts";

export type SendIntakeResetLinks422 = Problem & {
  code?: SendIntakeResetLinks422Code;
};
