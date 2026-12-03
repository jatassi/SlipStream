import type { Problem } from "./problem.ts";
import type { ResendSignupLink503Code } from "./resendSignupLink503Code.ts";

export type ResendSignupLink503 = Problem & {
  code?: ResendSignupLink503Code;
  until?: string;
};
