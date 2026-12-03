import type { Problem } from "./problem.ts";
import type { RedeemResetLink503Code } from "./redeemResetLink503Code.ts";

export type RedeemResetLink503 = Problem & {
  code?: RedeemResetLink503Code;
  until?: string;
};
