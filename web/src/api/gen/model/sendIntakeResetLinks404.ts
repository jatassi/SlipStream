import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks404Code } from "./sendIntakeResetLinks404Code.ts";

export type SendIntakeResetLinks404 = Problem & {
  code?: SendIntakeResetLinks404Code;
};
