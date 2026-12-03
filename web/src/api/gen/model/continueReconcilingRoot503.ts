import type { ContinueReconcilingRoot503Code } from "./continueReconcilingRoot503Code.ts";
import type { Problem } from "./problem.ts";

export type ContinueReconcilingRoot503 = Problem & {
  code?: ContinueReconcilingRoot503Code;
  until?: string;
};
