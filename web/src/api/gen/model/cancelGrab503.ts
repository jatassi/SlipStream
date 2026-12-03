import type { CancelGrab503Code } from "./cancelGrab503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelGrab503 = Problem & {
  code?: CancelGrab503Code;
  until?: string;
};
