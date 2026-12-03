import type { DenyRequest503Code } from "./denyRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest503 = Problem & {
  code?: DenyRequest503Code;
  until?: string;
};
