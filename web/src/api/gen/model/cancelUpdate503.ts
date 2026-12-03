import type { CancelUpdate503Code } from "./cancelUpdate503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelUpdate503 = Problem & {
  code?: CancelUpdate503Code;
  until?: string;
};
