import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks409Code } from "./sendIntakeResetLinks409Code.ts";

export type SendIntakeResetLinks409 = Problem & {
  code?: SendIntakeResetLinks409Code;
};
