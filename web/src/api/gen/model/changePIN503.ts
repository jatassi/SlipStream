import type { ChangePIN503Code } from "./changePIN503Code.ts";
import type { Problem } from "./problem.ts";

export type ChangePIN503 = Problem & {
  code?: ChangePIN503Code;
  until?: string;
};
