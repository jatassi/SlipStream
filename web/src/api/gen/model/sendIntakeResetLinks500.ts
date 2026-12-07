import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks500Code } from "./sendIntakeResetLinks500Code.ts";

export type SendIntakeResetLinks500 = Problem & {
  code?: SendIntakeResetLinks500Code;
};
