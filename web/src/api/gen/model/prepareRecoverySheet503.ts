import type { PrepareRecoverySheet503Code } from "./prepareRecoverySheet503Code.ts";
import type { Problem } from "./problem.ts";

export type PrepareRecoverySheet503 = Problem & {
  code?: PrepareRecoverySheet503Code;
  until?: string;
};
