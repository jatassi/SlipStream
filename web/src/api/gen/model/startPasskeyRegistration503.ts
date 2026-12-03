import type { Problem } from "./problem.ts";
import type { StartPasskeyRegistration503Code } from "./startPasskeyRegistration503Code.ts";

export type StartPasskeyRegistration503 = Problem & {
  code?: StartPasskeyRegistration503Code;
  until?: string;
};
