import type { Problem } from "./problem.ts";
import type { StartPasskeySignIn503Code } from "./startPasskeySignIn503Code.ts";

export type StartPasskeySignIn503 = Problem & {
  code?: StartPasskeySignIn503Code;
  until?: string;
};
