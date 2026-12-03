import type { CheckSetupCode503Code } from "./checkSetupCode503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckSetupCode503 = Problem & {
  code?: CheckSetupCode503Code;
  until?: string;
};
