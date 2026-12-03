import type { Problem } from "./problem.ts";
import type { RedeemSignupLink503Code } from "./redeemSignupLink503Code.ts";

export type RedeemSignupLink503 = Problem & {
  code?: RedeemSignupLink503Code;
  until?: string;
};
