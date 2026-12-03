import type { FinishPasskeyRegistration503Code } from "./finishPasskeyRegistration503Code.ts";
import type { Problem } from "./problem.ts";

export type FinishPasskeyRegistration503 = Problem & {
  code?: FinishPasskeyRegistration503Code;
  until?: string;
};
