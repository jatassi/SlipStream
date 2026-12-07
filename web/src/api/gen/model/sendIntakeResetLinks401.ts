import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks401Code } from "./sendIntakeResetLinks401Code.ts";

export type SendIntakeResetLinks401 = Problem & {
  code?: SendIntakeResetLinks401Code;
};
