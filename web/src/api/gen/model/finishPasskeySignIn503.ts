import type { FinishPasskeySignIn503Code } from "./finishPasskeySignIn503Code.ts";
import type { Problem } from "./problem.ts";

export type FinishPasskeySignIn503 = Problem & {
  code?: FinishPasskeySignIn503Code;
  until?: string;
};
