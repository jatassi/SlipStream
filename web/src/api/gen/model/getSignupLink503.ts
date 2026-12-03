import type { GetSignupLink503Code } from "./getSignupLink503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSignupLink503 = Problem & {
  code?: GetSignupLink503Code;
  until?: string;
};
