import type { Problem } from "./problem.ts";
import type { SendIntakeResetLinks403Code } from "./sendIntakeResetLinks403Code.ts";

export type SendIntakeResetLinks403 = Problem & {
  code?: SendIntakeResetLinks403Code;
};
